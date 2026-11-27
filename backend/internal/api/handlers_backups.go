package api

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"amirpanel/internal/audit"
	"amirpanel/internal/auth"
	"amirpanel/internal/database"
	"amirpanel/internal/models"
)

// dumpTables are backed up in this order.
var dumpTables = []string{
	"admins", "sessions", "nodes", "inbounds", "clients", "subscriptions",
	"traffic_daily", "outbounds", "routing_rules", "backups", "audit_logs", "settings",
}

// dropOrder is child-first for FK-safe drops.
var dropOrder = []string{
	"sessions", "subscriptions", "traffic_daily", "routing_rules", "outbounds",
	"clients", "inbounds", "backups", "audit_logs", "settings", "nodes", "admins", "schema_migrations",
}

// --- dump ----------------------------------------------------------------

// dumpDatabase writes a line-oriented, type-safe dump: one TABLE header and
// JSON-encoded rows (safe to parse line by line).
func (s *Server) dumpDatabase(ctx context.Context, w io.Writer) error {
	bw := bufio.NewWriter(w)
	defer bw.Flush()
	for _, table := range dumpTables {
		rows, err := s.Store.DB.Query(ctx, `SELECT * FROM `+table)
		if err != nil {
			return fmt.Errorf("dump %s: %w", table, err)
		}
		cols, _ := rows.Columns()
		fmt.Fprintf(bw, "T %s|%s\n", table, strings.Join(cols, ","))
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		for rows.Next() {
			if err := rows.Scan(ptrs...); err != nil {
				rows.Close()
				return err
			}
			enc := make([]any, len(vals))
			for i, v := range vals {
				enc[i] = jsonValue(v)
			}
			line, _ := json.Marshal(enc)
			bw.WriteString("R ")
			bw.Write(line)
			bw.WriteByte('\n')
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil
}

// jsonValue normalizes a scanned DB value for JSON encoding.
func jsonValue(v any) any {
	switch t := v.(type) {
	case nil:
		return nil
	case []byte:
		return string(t)
	case time.Time:
		return t.UTC().Format(time.RFC3339Nano)
	default:
		return v
	}
}

// sqlLiteral converts a JSON-decoded value to a SQL literal.
func sqlLiteral(v any) string {
	switch t := v.(type) {
	case nil:
		return "NULL"
	case bool:
		if t {
			return "TRUE"
		}
		return "FALSE"
	case string:
		return "'" + strings.ReplaceAll(t, "'", "''") + "'"
	case float64:
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprintf("%g", t)
	default:
		b, _ := json.Marshal(t)
		return "'" + strings.ReplaceAll(string(b), "'", "''") + "'"
	}
}

// restoreDatabase replays a dump into the (recreated) schema.
func (s *Server) restoreDatabase(ctx context.Context, dump io.Reader) error {
	scanner := bufio.NewScanner(dump)
	scanner.Buffer(make([]byte, 1024*1024), 16*1024*1024)

	var curTable string
	var curCols []string
	var statements []string

	flush := func() error {
		for _, st := range statements {
			if _, err := s.Store.DB.Exec(ctx, st); err != nil {
				return fmt.Errorf("restore statement failed (%s): %w", curTable, err)
			}
		}
		statements = nil
		return nil
	}

	// phase 1: drop and recreate schema
	for _, t := range dropOrder {
		if s.Store.DB.Driver == "postgres" {
			if _, err := s.Store.DB.Exec(ctx, `DROP TABLE IF EXISTS `+t+` CASCADE`); err != nil {
				return err
			}
		} else {
			if _, err := s.Store.DB.Exec(ctx, `DROP TABLE IF EXISTS `+t); err != nil {
				return err
			}
		}
	}
	if err := database.Migrate(s.Store.DB); err != nil {
		return fmt.Errorf("recreate schema: %w", err)
	}

	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "T "):
			if err := flush(); err != nil {
				return err
			}
			parts := strings.SplitN(line[2:], "|", 2)
			curTable = parts[0]
			if len(parts) == 2 && parts[1] != "" {
				curCols = strings.Split(parts[1], ",")
			} else {
				curCols = nil
			}
		case strings.HasPrefix(line, "R "):
			var row []any
			if err := json.Unmarshal([]byte(line[2:]), &row); err != nil {
				return fmt.Errorf("corrupt dump row for %s: %w", curTable, err)
			}
			lits := make([]string, len(row))
			for i, v := range row {
				lits[i] = sqlLiteral(v)
			}
			stmt := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
				curTable, strings.Join(curCols, ", "), strings.Join(lits, ", "))
			statements = append(statements, stmt)
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return flush()
}

// --- backup archive --------------------------------------------------------

// createBackup builds a .tar.gz backup (manifest + database dump + xray config).
// Returns the backup record id and file name.
func (s *Server) createBackup(ctx context.Context, note, username, ip string) (int64, string, error) {
	dir := s.Cfg.BackupsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return 0, "", err
	}
	schemaVer, _ := database.CurrentVersion(s.Store.DB)
	// timestamp + random suffix so multiple backups within one second are unique
	filename := fmt.Sprintf("amir-panel-backup-%s-%s.tar.gz",
		time.Now().UTC().Format("20060102-150405"), auth.RandomToken(4))
	path := filepath.Join(dir, filename)

	f, err := os.Create(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)

	addFile := func(name string, content []byte) error {
		hdr := &tar.Header{Name: name, Mode: 0o600, Size: int64(len(content)), ModTime: time.Now().UTC()}
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		_, err := tw.Write(content)
		return err
	}

	manifest, _ := json.MarshalIndent(map[string]any{
		"app": "amir-panel", "version": s.Version, "schema_version": schemaVer,
		"created_at": time.Now().UTC(), "note": note,
	}, "", "  ")
	if err := addFile("manifest.json", manifest); err != nil {
		return 0, "", err
	}

	pr, pw := io.Pipe()
	dumpErr := make(chan error, 1)
	go func() {
		err := s.dumpDatabase(ctx, pw)
		_ = pw.CloseWithError(err)
		dumpErr <- err
	}()
	dumpData, err := io.ReadAll(pr)
	if err != nil {
		return 0, "", fmt.Errorf("database dump failed: %w", err)
	}
	if err := <-dumpErr; err != nil {
		return 0, "", fmt.Errorf("database dump failed: %w", err)
	}
	if err := addFile("database.dump", dumpData); err != nil {
		return 0, "", err
	}

	if xcfg, err := os.ReadFile(s.Cfg.XrayConfig); err == nil {
		_ = addFile("xray/config.json", xcfg)
	}

	if err := tw.Close(); err != nil {
		return 0, "", err
	}
	if err := gz.Close(); err != nil {
		return 0, "", err
	}
	if err := f.Sync(); err != nil {
		return 0, "", err
	}
	fi, _ := f.Stat()
	size := fi.Size()

	// retention
	if err := s.applyRetention(ctx); err != nil {
		return 0, "", err
	}

	id, err := s.Store.SaveBackup(ctx, filename, size, note, schemaVer)
	if err != nil {
		return 0, "", err
	}
	audit.Log(s.Store.DB, auth.AdminID(ctx), username, audit.ActionBackupCreate,
		"backup/"+itoa(id), fmt.Sprintf("backup %s created (%d bytes)", filename, size), ip)
	return id, filename, nil
}

func (s *Server) applyRetention(ctx context.Context) error {
	settings, _ := s.Store.AllSettings(ctx)
	var keep int
	fmt.Sscanf(settings["backup_retention"], "%d", &keep)
	if keep <= 0 {
		keep = 20
	}
	list, err := s.Store.ListBackups(ctx)
	if err != nil {
		return err
	}
	if len(list) <= keep {
		return nil
	}
	for _, b := range list[keep:] {
		_ = os.Remove(filepath.Join(s.Cfg.BackupsDir(), b.Filename))
		_ = s.Store.DeleteBackup(ctx, b.ID)
	}
	return nil
}

// --- handlers --------------------------------------------------------------

func (s *Server) handleListBackups(w http.ResponseWriter, r *http.Request) {
	list, err := s.Store.ListBackups(r.Context())
	if err != nil {
		Err(w, 500, "failed to list backups")
		return
	}
	if list == nil {
		list = []models.Backup{}
	}
	JSON(w, 200, list)
}

func (s *Server) handleCreateBackup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Note string `json:"note"`
	}
	_ = Decode(r, &req)
	_, filename, err := s.createBackup(r.Context(), req.Note, s.adminUsername(r), auth.ClientIP(r))
	if err != nil {
		Err(w, 500, "backup failed: "+err.Error())
		return
	}
	JSON(w, 201, map[string]string{"filename": filename})
}

func (s *Server) handleDownloadBackup(w http.ResponseWriter, r *http.Request) {
	b, err := s.Store.GetBackup(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "backup not found")
		return
	}
	path := filepath.Join(s.Cfg.BackupsDir(), b.Filename)
	f, err := os.Open(path)
	if err != nil {
		Err(w, 404, "backup file is missing on disk")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/gzip")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", b.Filename))
	_, _ = io.Copy(w, f)
}

func (s *Server) handleDeleteBackup(w http.ResponseWriter, r *http.Request) {
	b, err := s.Store.GetBackup(r.Context(), PathID(r))
	if err != nil {
		Err(w, 404, "backup not found")
		return
	}
	if err := os.Remove(filepath.Join(s.Cfg.BackupsDir(), b.Filename)); err != nil && !os.IsNotExist(err) {
		Err(w, 500, "failed to delete backup file")
		return
	}
	if err := s.Store.DeleteBackup(r.Context(), b.ID); err != nil {
		Err(w, 500, "failed to delete backup record")
		return
	}
	audit.Log(s.Store.DB, auth.AdminID(r.Context()), s.adminUsername(r), audit.ActionBackupDelete,
		"backup/"+itoa(b.ID), "deleted "+b.Filename, auth.ClientIP(r))
	JSON(w, 200, map[string]bool{"ok": true})
}

// handleRestoreBackup validates and restores a backup after creating a
// safety backup of the current state.
func (s *Server) handleRestoreBackup(w http.ResponseWriter, r *http.Request) {
	id := PathID(r)
	b, err := s.Store.GetBackup(r.Context(), id)
	if err != nil {
		Err(w, 404, "backup not found")
		return
	}
	path := filepath.Join(s.Cfg.BackupsDir(), b.Filename)
	f, err := os.Open(path)
	if err != nil {
		Err(w, 404, "backup file is missing on disk")
		return
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		Err(w, 400, "backup archive is corrupted")
		return
	}
	tw := tar.NewReader(gz)

	var manifest struct {
		App           string `json:"app"`
		SchemaVersion string `json:"schema_version"`
	}
	var dumpData []byte
	var xrayConfig []byte
	for {
		hdr, err := tw.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			Err(w, 400, "backup archive is corrupted")
			return
		}
		data, _ := io.ReadAll(tw)
		switch hdr.Name {
		case "manifest.json":
			_ = json.Unmarshal(data, &manifest)
		case "database.dump":
			dumpData = data
		case "xray/config.json":
			xrayConfig = data
		}
	}
	if manifest.App != "amir-panel" || dumpData == nil {
		Err(w, 400, "this file is not a valid Amir Panel backup (manifest or database dump missing)")
		return
	}
	currentSchema, _ := database.CurrentVersion(s.Store.DB)
	if manifest.SchemaVersion != currentSchema {
		Errf(w, 400,
			"backup schema version %s does not match the running schema %s; upgrade the panel and create matching backups",
			manifest.SchemaVersion, currentSchema)
		return
	}

	// safety backup of the current state before destroying anything
	if _, _, err := s.createBackup(r.Context(), "automatic safety backup before restore", "system", auth.ClientIP(r)); err != nil {
		Err(w, 500, "failed to create the pre-restore safety backup; restore aborted: "+err.Error())
		return
	}

	if err := s.restoreDatabase(r.Context(), strings.NewReader(string(dumpData))); err != nil {
		Err(w, 500, "restore failed: "+err.Error())
		return
	}
	if len(xrayConfig) > 0 {
		if err := os.MkdirAll(filepath.Dir(s.Cfg.XrayConfig), 0o755); err == nil {
			tmp := s.Cfg.XrayConfig + ".restore-tmp"
			if err := os.WriteFile(tmp, xrayConfig, 0o600); err == nil {
				_ = os.Rename(tmp, s.Cfg.XrayConfig)
			}
		}
	}
	// restart local xray with the restored configuration
	if s.Cfg.XrayManage != "none" {
		if running, _, _, _ := s.Xray.Status(); running {
			_ = s.Xray.Restart(r.Context())
		}
	}
	audit.Log(s.Store.DB, auth.AdminID(r.Context()), s.adminUsername(r), audit.ActionBackupRestore,
		"backup/"+itoa(id), "restored "+b.Filename, auth.ClientIP(r))
	JSON(w, 200, map[string]bool{"ok": true})
}
