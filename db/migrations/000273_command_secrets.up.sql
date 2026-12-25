-- Till PINs and passwords stayed in branch_commands in plain text after the till
-- had them. Keys must match commandSecretKeys in api/command_secrets.go.
CREATE FUNCTION without_command_secrets(p jsonb) RETURNS jsonb
LANGUAGE sql IMMUTABLE AS $$
  SELECT CASE WHEN jsonb_typeof(p) <> 'object' THEN p ELSE COALESCE((
    SELECT jsonb_object_agg(e.key, CASE WHEN e.key IN (
      'pin', 'admin_password', 'attendance_approver_password', 'akuvox_password', 'akuvox_panel_password'
    ) THEN 'null'::jsonb ELSE e.value END)
    FROM jsonb_each(p) e
  ), p) END
$$;

-- A command still waiting keeps its secret: the till hasn't had it yet.
UPDATE branch_commands
SET payload = without_command_secrets(payload)
WHERE status <> 'pending'
  AND payload IS DISTINCT FROM without_command_secrets(payload);
