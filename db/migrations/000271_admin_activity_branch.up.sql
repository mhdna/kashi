-- Which branch a change in kashi was made to, for the changes made on a
-- branch's own routes (/branches/:id/...). The till's Manager page shows a
-- branch only its own entries (ListBranchManagerChanges), and until now the
-- branch was only written into the summary's wording.
--
-- Entries from before this stay NULL and are never shown on a till: their
-- only link to a branch is its name at the time, and a branch renamed since
-- could match another one's entries.
ALTER TABLE admin_activities ADD COLUMN branch_id bigint REFERENCES branches (id) ON DELETE SET NULL;

CREATE INDEX admin_activities_branch_id_created_at_idx
  ON admin_activities (branch_id, created_at DESC, id DESC) WHERE branch_id IS NOT NULL;
