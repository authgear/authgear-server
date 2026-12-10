INSERT INTO _portal_app_collaborator (id, app_id, user_id, created_at, updated_at, role)
VALUES ('{{ .AppID }}-collaborator', '{{ .AppID }}', '{{ .AppID }}-owner', NOW(), NOW(), 'owner');
