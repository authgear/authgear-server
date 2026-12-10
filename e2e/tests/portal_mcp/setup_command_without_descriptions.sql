-- The MCP resource as an earlier version of the setup command left it:
-- every client category allowed, but no scope descriptions.
INSERT INTO _auth_resource (id, app_id, created_at, updated_at, uri, access_policy)
VALUES (
    '{{ .AppID }}-mcp-resource', '{{ .AppID }}', NOW(), NOW(), 'http://localhost:4004/api/mcp',
    '{"allow_static_first_party_client_access": true, "allow_static_third_party_client_access": true, "allow_dynamic_first_party_client_access": true, "allow_dynamic_third_party_client_access": true}'
);

INSERT INTO _auth_resource_scope (id, app_id, created_at, updated_at, resource_id, scope, description, access_policy)
VALUES
    (
        '{{ .AppID }}-mcp-scope-read', '{{ .AppID }}', NOW(), NOW(), '{{ .AppID }}-mcp-resource', 'projects:read', NULL,
        '{"allow_static_first_party_client_access": true, "allow_static_third_party_client_access": true, "allow_dynamic_first_party_client_access": true, "allow_dynamic_third_party_client_access": true}'
    ),
    (
        '{{ .AppID }}-mcp-scope-write', '{{ .AppID }}', NOW(), NOW(), '{{ .AppID }}-mcp-resource', 'projects:write', NULL,
        '{"allow_static_first_party_client_access": true, "allow_static_third_party_client_access": true, "allow_dynamic_first_party_client_access": true, "allow_dynamic_third_party_client_access": true}'
    );
