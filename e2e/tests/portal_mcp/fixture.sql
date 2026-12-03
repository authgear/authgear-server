-- The portal (localhost:4004) and site admin (localhost:4003) trust the
-- Authgear endpoint http://localhost:4000, which is e2e-portal.
INSERT INTO _portal_domain (id, app_id, created_at, domain, apex_domain, verification_nonce, is_custom)
VALUES ('00000000-0000-0000-0000-000000000010', 'e2e-portal', NOW(), 'localhost', 'localhost', 'e2e-localhost-nonce', false)
ON CONFLICT DO NOTHING;

-- A user of its own, so that list_projects is not affected by the
-- collaborators other tests give the site admin actor.
INSERT INTO _auth_user (
    id, app_id, created_at, updated_at, last_login_at, login_at,
    is_disabled, disable_reason, standard_attributes, custom_attributes,
    is_deactivated, delete_at, is_anonymized, anonymize_at, anonymized_at,
    last_indexed_at, require_reindex_after
)
VALUES (
    '00000000-0000-0000-0000-00000000c001', 'e2e-portal', NOW(), NOW(), NULL, NULL,
    false, NULL, '{"email": "mcp@example.com"}', '{}',
    false, NULL, false, NULL, NULL, NOW(), NOW()
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO _portal_app_collaborator (id, app_id, user_id, created_at, updated_at, role)
VALUES (gen_random_uuid()::text, 'e2e-portal', '00000000-0000-0000-0000-00000000c001', NOW(), NOW(), 'owner')
ON CONFLICT (app_id, user_id) DO NOTHING;

-- The MCP resource, as `authgear-portal internal mcp setup` registers it.
INSERT INTO _auth_resource (id, app_id, created_at, updated_at, uri, access_policy)
VALUES (
    '00000000-0000-0000-0000-00000000c010', 'e2e-portal', NOW(), NOW(), 'http://localhost:4004/api/mcp',
    '{"allow_static_first_party_client_access": true, "allow_static_third_party_client_access": true, "allow_dynamic_first_party_client_access": true, "allow_dynamic_third_party_client_access": true}'
)
ON CONFLICT (app_id, uri) DO NOTHING;

INSERT INTO _auth_resource_scope (id, app_id, created_at, updated_at, resource_id, scope, access_policy)
SELECT gen_random_uuid()::text, 'e2e-portal', NOW(), NOW(), r.id, s.scope,
    '{"allow_static_first_party_client_access": true, "allow_static_third_party_client_access": true, "allow_dynamic_first_party_client_access": true, "allow_dynamic_third_party_client_access": true}'
FROM _auth_resource r, (VALUES ('projects:read'), ('projects:write')) AS s(scope)
WHERE r.app_id = 'e2e-portal' AND r.uri = 'http://localhost:4004/api/mcp'
ON CONFLICT (app_id, resource_id, scope) DO NOTHING;
