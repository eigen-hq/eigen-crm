-- What came from a device that had no network: each input counts once, however often it is sent.
-- A row goes when the device may no longer send it.
CREATE TABLE x_later (
  sub TEXT NOT NULL,
  key TEXT NOT NULL,
  at TEXT NOT NULL,
  PRIMARY KEY (sub, key)
);
CREATE INDEX x_later_at ON x_later(at);
