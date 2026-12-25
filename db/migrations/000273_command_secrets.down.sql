-- The cleared PINs and passwords can't come back.
DROP FUNCTION IF EXISTS without_command_secrets(jsonb);
