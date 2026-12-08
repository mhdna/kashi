-- The "please pay" card the branch's tills show after each checkout (kashi-pos
-- settings.payment_reminder, payment_reminder.go): JSON, '' when off.
-- Additive, so a rollback keeps working.
ALTER TABLE branch_settings ADD COLUMN payment_reminder text NOT NULL DEFAULT '';
