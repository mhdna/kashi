-- Emailed reports can attach one file per register instead of one file for
-- everything (api/email_report.go). app_settings holds the default the send
-- dialog and new schedules start from; each schedule keeps its own choice.
ALTER TABLE app_settings ADD COLUMN email_split_by_register boolean NOT NULL DEFAULT false;
ALTER TABLE email_schedules ADD COLUMN split_by_register boolean NOT NULL DEFAULT false;
