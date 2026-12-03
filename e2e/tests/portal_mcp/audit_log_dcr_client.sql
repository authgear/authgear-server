-- A DCR client of the portal's Authgear project, as an MCP client registers
-- itself. Its client_id is opaque, so the audit log also needs its name.
INSERT INTO _auth_oauth_client (
  id, app_id, client_id, source, created_at, updated_at, last_fetched_at,
  kind, application_type, client_name, redirect_uris, grant_types, response_types
) VALUES (
  '00000000-0000-0000-0000-00000000c020',
  'e2e-portal',
  'dcrc_portal_mcp_audit_log_test',
  'DCR',
  NOW(), NOW(), NULL,
  'THIRD_PARTY', 'web', 'Example DCR MCP Client',
  '["http://127.0.0.1:9000/cb"]', '["authorization_code","refresh_token"]', '["code"]'
)
ON CONFLICT (app_id, client_id) DO NOTHING;
