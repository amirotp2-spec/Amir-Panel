// Shared API types mirroring the Go backend models.

export interface Admin {
  id: number
  username: string
  created_at: string
  updated_at: string
  last_login_at: string | null
}

export interface Node {
  id: number
  name: string
  address: string
  public_addr: string
  api_port: number
  api_secure: boolean
  enabled: boolean
  is_local: boolean
  status: string
  last_check: string | null
  latency_ms: number | null
  os_info: string
  arch: string
  xray_version: string
  cpu_percent: number | null
  ram_percent: number | null
  ram_total: number | null
  uptime_seconds: number | null
  conns: number | null
  config_applied: boolean
  created_at: string
  updated_at: string
}

export interface Inbound {
  id: number
  node_id: number
  name: string
  tag: string
  protocol: string
  listen: string
  port: number
  network: string
  security: string
  sni: string
  host_header: string
  path: string
  service_name: string
  flow: string
  cert_file: string
  key_file: string
  reality_dest: string
  reality_private: string
  reality_short: string
  sniffing: boolean
  enabled: boolean
  settings_json: string
  stream_json: string
  created_at: string
  updated_at: string
}

export interface Client {
  id: number
  inbound_id: number
  name: string
  email: string
  uuid: string
  flow: string
  traffic_limit: number
  used_up: number
  used_down: number
  expires_at: string | null
  enabled: boolean
  notes: string
  created_at: string
  updated_at: string
  last_activity: string | null
}

export interface ClientConfig {
  protocol: string
  uri: string
  vmess_json?: string
  node: string
  node_id: number
  inbound: string
  inbound_id: number
  address: string
  port: number
  network: string
  security: string
  uuid: string
  email: string
}

export interface SubscriptionRow {
  id: number
  client_id: number
  token: string
  url: string
  created_at: string
  rotated_at?: string
  revoked: boolean
  client_name: string
  email: string
  client_enabled: boolean
  traffic_limit: number
  used_up: number
  used_down: number
  inbound_id: number
  expires_at?: string
}

export interface TrafficPoint {
  bucket: string
  up: number
  down: number
}

export interface Dashboard {
  nodes_total: number
  nodes_online: number
  nodes_offline: number
  clients_total: number
  clients_active: number
  clients_expired: number
  clients_disabled: number
  clients_quota: number
  total_up: number
  total_down: number
  today_up: number
  today_down: number
  active_connections: number
  conns_known: boolean
  recent_activity: AuditLog[] | null
  node_health: Node[] | null
  expiring_soon: Client[] | null
  series: TrafficPoint[] | null
  cpu_percent: number | null
  ram_percent: number | null
}

export interface TrafficResponse {
  range: string
  series: TrafficPoint[]
  total_up: number
  total_down: number
  today_up: number
  today_down: number
  top_clients: { id: number; name: string; email: string; up: number; down: number }[]
  input_totals: { id: number; name: string; tag: string; protocol: string; up: number; down: number }[]
}

export interface Outbound {
  id: number
  node_id: number
  tag: string
  protocol: string
  settings_json: string
  stream_json: string
  enabled: boolean
  sort: number
  created_at: string
}

export interface RoutingRule {
  id: number
  node_id: number
  priority: number
  outbound_tag: string
  domains_json: string
  ips_json: string
  protocol_json: string
  inbound_tag: string
  port: string
  network: string
  enabled: boolean
}

export interface Backup {
  id: number
  filename: string
  size_bytes: number
  note: string
  schema_version: string
  created_at: string
}

export interface AuditLog {
  id: number
  ts: string
  admin_id: number | null
  username: string
  action: string
  target: string
  detail: string
  ip: string
}

export interface SystemInfo {
  app_version: string
  go_version: string
  os: string
  arch: string
  db_driver: string
  panel_uptime: number
  server_time: string
  xray: {
    binary: string
    version: string
    manage_mode: string
    config_path: string
    api_port: number
    running: boolean
    pid: number
    uptime: number
    last_error: string
  }
}
