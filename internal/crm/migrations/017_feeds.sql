-- The calendars people keep at Google, Outlook, Apple and the like, each read at its secret address. busy is
-- when they have something on, [[from, to], …], and nothing of what it is.
CREATE TABLE x_feed (
  id INTEGER PRIMARY KEY,
  sub TEXT NOT NULL,
  secret TEXT NOT NULL,
  hash TEXT NOT NULL,
  name TEXT NOT NULL,
  host TEXT NOT NULL,
  at TEXT NOT NULL,
  read_at TEXT NOT NULL,
  tried_at TEXT NOT NULL,
  fault TEXT NOT NULL DEFAULT '',
  busy TEXT NOT NULL DEFAULT '[]',
  UNIQUE (sub, hash)
);

-- The meetings with customers that came from one of them. said is what the calendar said of it last: only a change
-- there changes it here, so that what somebody did here holds. Empty: it is gone there. Without a feed: its calendar
-- is disconnected, and follows it again once it is back.
CREATE TABLE x_fed (
  moment_id INTEGER PRIMARY KEY REFERENCES moment(id) ON DELETE CASCADE,
  feed_id INTEGER REFERENCES x_feed(id) ON DELETE SET NULL,
  said TEXT NOT NULL
);
CREATE INDEX x_fed_feed ON x_fed(feed_id);
