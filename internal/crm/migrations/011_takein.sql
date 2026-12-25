-- The number a deal has in the program it came from (pipedrive:17), and what the last list said of it:
-- a newer one changes only what nobody has changed here since.
ALTER TABLE deal ADD COLUMN ext TEXT NOT NULL DEFAULT '';
ALTER TABLE deal ADD COLUMN ext_was TEXT NOT NULL DEFAULT '';
CREATE INDEX deal_ext ON deal(ext) WHERE ext<>'';
