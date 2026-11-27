# Amir Panel — REST API

Base URL: `/api` (session cookie + `X-CSRF-Token` header on all mutating requests).
Public endpoints: `GET /healthz`, `GET /sub/{token}`, `GET /sub/{token}/raw`, `POST /api/setup`, `POST /api/login`, `GET /api/me`.

All responses are JSON (`{"error": "..."}` on failure with a proper HTTP status).
Pagination: none (resource sets are small); `limit` supported on `/api/logs`.

## Authentication

| method | path | description |
|---|---|---|
| POST | `/api/setup` | Create the first admin `{username, password}`. 409 once an admin exists. Rate limited. |
| POST | `/api/login` | `{username, password}` → sets `amir_session` cookie, returns `{admin, csrf}`. Rate limited (burst 5, refill 1/min/IP). |
| GET | `/api/me` | `{needs_setup, admin, csrf}` — public. |
| POST | `/api/logout` | Destroy the session. |
| POST | `/api/change-password` | `{current, new}` — verifies the current password (Argon2id). |

Mutating requests (`POST/PUT/PATCH/DELETE`) must send the session's CSRF token in the `X-CSRF-Token` header — `403` otherwise.

## Nodes

| method | path | description |
|---|---|---|
| GET | `/api/nodes` | List nodes with live health data. |
| POST | `/api/nodes` | Create `{name, address, public_addr?, api_port?, api_secure?, enabled?}`. |
| GET / PUT / DELETE | `/api/nodes/{id}` | Read / update / delete (cascades inbounds + clients). |
| POST | `/api/nodes/{id}/enable` · `/disable` | Toggle. |
| POST | `/api/nodes/{id}/test` | TCP connect to the API address; returns `{ok, latency_ms}`. |
| POST | `/api/nodes/{id}/refresh` | Probe the Xray stats API; updates status/latency/version/runtime info. |
| POST | `/api/nodes/{id}/apply` | Render → validate → backup → write → restart (local node); render for remote nodes. Fails closed on validation errors. |
| GET | `/api/nodes/{id}/config.json` | Download the rendered configuration. |

## Inbounds

| method | path | description |
|---|---|---|
| GET | `/api/inbounds?node_id=` | List. |
| POST | `/api/inbounds` | Create. Fields: `node_id, name, tag, protocol(vless\|vmess\|trojan), listen, port, network(tcp\|ws\|grpc\|http\|kcp\|httpupgrade), security(none\|tls\|reality), sni, host_header, path, service_name, flow, cert_file, key_file, reality_dest, reality_private, reality_short, sniffing, enabled, settings_json, stream_json`. Validated; 400 with reasons. 409 on duplicate tag/port. |
| GET / PUT / DELETE | `/api/inbounds/{id}` | Read / update / delete. |
| POST | `/api/inbounds/{id}/duplicate` · `/enable` · `/disable` | Actions. |
| POST | `/api/inbounds/{id}/validate` | Structural + binary (`xray run -test`) validation of the whole node config; returns problems. |
| POST | `/api/inbounds/{id}/apply` | Apply the node configuration. |
| POST | `/api/inbounds/{id}/reality-keypair` | Generate an X25519 keypair (`xray x25519`-compatible base64url). |

## Clients

| method | path | description |
|---|---|---|
| GET | `/api/clients?node_id=&inbound_id=&search=` | List. |
| POST | `/api/clients` | Create `{inbound_id, name, email, uuid?, flow?, traffic_limit?, expires_at?, enabled?, notes?}`. UUID auto-generated when empty; `email` is the globally unique Xray user id. |
| GET / PUT / DELETE | `/api/clients/{id}` | Read / update / delete (subscription cascades). |
| POST | `/api/clients/{id}/enable` · `/disable` | Toggle. |
| POST | `/api/clients/{id}/reset-traffic` | Zero counters and daily history. |
| POST | `/api/clients/{id}/extend` | `{days}` — extends expiry. |
| POST | `/api/clients/{id}/regenerate-sub` | Rotate the subscription token. |
| GET | `/api/clients/{id}/config` | The real generated configuration: `{protocol, uri, vmess_json?, node, inbound, address, port, network, security, uuid, email}`. |
| GET | `/api/clients/{id}/subscription` | `{id, token, url, created_at}`. |

## Subscriptions

| method | path | description |
|---|---|---|
| GET | `/api/subscriptions` | All tokens with client info + resolved URLs. |
| POST | `/api/subscriptions/{id}/rotate` | Revoke + issue a new token. |
| POST | `/api/subscriptions/{id}/revoke` | Disable the token permanently. |

**Public subscription endpoint** (no auth — the token is the credential):

```
GET /sub/{token}       → base64 share link(s), text/plain
GET /sub/{token}/raw   → raw link(s)
```

Headers: `Subscription-Userinfo: upload=…; download=…; total=…; expire=…`, `Profile-Update-Interval: 24`.
Status codes: `200` ok · `403` client disabled / expired / over quota (human-readable body) · `404` unknown or revoked token · `503` inbound or node unavailable.

## Dashboard & Traffic

| method | path | description |
|---|---|---|
| GET | `/api/dashboard?node_id=` | Aggregated counters, node health, recent activity, expiring clients, 14-day series, CPU/RAM. |
| GET | `/api/traffic?range=daily\|weekly\|monthly&node_id=` | Series, totals, top clients (30d), per-inbound totals. |

## Routing

| method | path | description |
|---|---|---|
| GET | `/api/routing?node_id=` | List rules (priority order). |
| POST | `/api/routing` | Create `{node_id, priority, outbound_tag, domains_json, ips_json, protocol_json, inbound_tag, port, network, enabled}` — validated against existing outbounds. |
| PUT / DELETE | `/api/routing/{id}` | Update / delete. |
| POST | `/api/routing/{id}/enable` · `/disable` | Toggle. |
| POST | `/api/routing/validate` | Validate a rule without saving. |

## Outbounds

| method | path | description |
|---|---|---|
| GET | `/api/outbounds?node_id=` | List. |
| POST | `/api/outbounds` | Create `{node_id, tag, protocol, settings_json, stream_json, enabled, sort}`. |
| PUT / DELETE | `/api/outbounds/{id}` | Update / delete. |
| POST | `/api/outbounds/{id}/enable` · `/disable` | Toggle. |
| POST | `/api/outbounds/validate` | Validate without saving. |

Built-in tags always present in the rendered config: `direct` (freedom), `blocked` (blackhole), `api`.

## Backups

| method | path | description |
|---|---|---|
| GET | `/api/backups` | List records. |
| POST | `/api/backups` | `{note?}` — create `.tar.gz` (database dump + Xray config + manifest). |
| GET | `/api/backups/{id}/download` | Download the archive. |
| POST | `/api/backups/{id}/restore` | Validate manifest + schema version → automatic safety backup → restore database and Xray config. |
| DELETE | `/api/backups/{id}` | Delete file + record. |

## Logs, Settings, System

| method | path | description |
|---|---|---|
| GET | `/api/logs?action=&limit=` | Audit entries (newest first). |
| GET | `/api/logs/xray` | Tail of the local Xray process log. |
| GET | `/api/settings` | All settings (defaults merged). |
| PUT | `/api/settings` | Update a subset: `language, theme, session_ttl_hours, quota_policy, expire_policy, traffic_interval_seconds, subscription_base_url, backup_retention, xray_loglevel, public_site_url`. |
| GET | `/api/system` | App/Go versions, OS, arch, DB driver, panel uptime, Xray binary/version/mode/status. |
| GET | `/api/xray/status` | Local Xray process state. |
| POST | `/api/xray/restart` | Restart local Xray (child or external mode). |

## Error codes

`400` validation (message lists the problems) · `401` unauthenticated · `403` CSRF failure / forbidden state · `404` missing resource / token · `409` duplicates (tag, port, email, existing admin) · `429` rate limited · `500` internal (safe messages, no internals leaked).
