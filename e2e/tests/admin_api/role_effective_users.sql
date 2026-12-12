-- user-a has reader directly, user-b through staff, user-c both ways, and
-- user-d neither. IDs share the app ID prefix, so they sort a < b < c < d.
INSERT INTO _auth_user ("id", "app_id", "created_at", "updated_at", "is_disabled", "standard_attributes")
VALUES
  ('{{ .AppID }}-user-a', '{{ .AppID }}', NOW(), NOW(), FALSE, '{}'),
  ('{{ .AppID }}-user-b', '{{ .AppID }}', NOW(), NOW(), FALSE, '{}'),
  ('{{ .AppID }}-user-c', '{{ .AppID }}', NOW(), NOW(), FALSE, '{}'),
  ('{{ .AppID }}-user-d', '{{ .AppID }}', NOW(), NOW(), FALSE, '{}');

INSERT INTO _auth_role ("id", "app_id", "created_at", "updated_at", "key")
VALUES ('{{ .AppID }}-role-reader', '{{ .AppID }}', NOW(), NOW(), 'reader');

INSERT INTO _auth_group ("id", "app_id", "created_at", "updated_at", "key")
VALUES ('{{ .AppID }}-group-staff', '{{ .AppID }}', NOW(), NOW(), 'staff');

INSERT INTO _auth_group_role ("id", "app_id", "created_at", "updated_at", "group_id", "role_id")
VALUES ('{{ .AppID }}-staff-reader', '{{ .AppID }}', NOW(), NOW(), '{{ .AppID }}-group-staff', '{{ .AppID }}-role-reader');

INSERT INTO _auth_user_role ("id", "app_id", "created_at", "updated_at", "user_id", "role_id")
VALUES
  ('{{ .AppID }}-a-reader', '{{ .AppID }}', NOW(), NOW(), '{{ .AppID }}-user-a', '{{ .AppID }}-role-reader'),
  ('{{ .AppID }}-c-reader', '{{ .AppID }}', NOW(), NOW(), '{{ .AppID }}-user-c', '{{ .AppID }}-role-reader');

INSERT INTO _auth_user_group ("id", "app_id", "created_at", "updated_at", "user_id", "group_id")
VALUES
  ('{{ .AppID }}-b-staff', '{{ .AppID }}', NOW(), NOW(), '{{ .AppID }}-user-b', '{{ .AppID }}-group-staff'),
  ('{{ .AppID }}-c-staff', '{{ .AppID }}', NOW(), NOW(), '{{ .AppID }}-user-c', '{{ .AppID }}-group-staff');
