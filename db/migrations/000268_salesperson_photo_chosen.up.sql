-- A punch photo someone chose by hand (a clear, centered door snapshot):
-- still source 'punch', so it is never sent to the attendance machine, but a
-- newer punch never replaces it. An upload replaces it and clears the flag.
ALTER TABLE salesperson_photos ADD COLUMN chosen boolean NOT NULL DEFAULT false;
