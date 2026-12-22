DROP INDEX IF EXISTS admin_activities_branch_id_created_at_idx;
ALTER TABLE admin_activities DROP COLUMN IF EXISTS branch_id;
