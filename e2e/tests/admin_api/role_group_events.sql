INSERT INTO _auth_user ("id", "app_id", "created_at", "updated_at", "is_disabled", "standard_attributes")
VALUES
  ('{{ .AppID }}-user-a', '{{ .AppID }}', NOW(), NOW(), FALSE, '{}'),
  ('{{ .AppID }}-user-b', '{{ .AppID }}', NOW(), NOW(), FALSE, '{}');

INSERT INTO _auth_role ("id", "app_id", "created_at", "updated_at", "key")
VALUES
  ('{{ .AppID }}-role-reader', '{{ .AppID }}', NOW(), NOW(), 'reader'),
  ('{{ .AppID }}-role-writer', '{{ .AppID }}', NOW(), NOW(), 'writer');

INSERT INTO _auth_group ("id", "app_id", "created_at", "updated_at", "key")
VALUES
  ('{{ .AppID }}-group-staff', '{{ .AppID }}', NOW(), NOW(), 'staff'),
  ('{{ .AppID }}-group-ops', '{{ .AppID }}', NOW(), NOW(), 'ops');

INSERT INTO _auth_group_role ("id", "app_id", "created_at", "updated_at", "group_id", "role_id")
VALUES
  ('{{ .AppID }}-ops-writer', '{{ .AppID }}', NOW(), NOW(), '{{ .AppID }}-group-ops', '{{ .AppID }}-role-writer');
