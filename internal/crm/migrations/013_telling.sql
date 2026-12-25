-- What was read out of a moment, to show it to whoever told it, so that they put right what is wrong: fact,
-- promise, kept, meeting, person, left, and of a deal amount, stage or day; ref is its number. read: it was
-- gone through, whether there was anything in it or not.
CREATE TABLE x_taken (
  moment_id INTEGER NOT NULL REFERENCES moment(id) ON DELETE CASCADE,
  what TEXT NOT NULL,
  ref INTEGER NOT NULL,
  at TEXT NOT NULL,
  PRIMARY KEY (moment_id, what, ref)
) WITHOUT ROWID;
CREATE INDEX x_taken_ref ON x_taken(what, ref);

-- Steps a person asked for: no rule clears them away.
CREATE TABLE x_asked (
  proposal_id INTEGER PRIMARY KEY
) WITHOUT ROWID;

-- How often an invitation of ours has changed since it went out. Calendars take a change only with a higher number.
ALTER TABLE moment ADD COLUMN seq INTEGER NOT NULL DEFAULT 0;

-- When a next step was last looked for with a company and none came of it, and why: so nobody looks again the
-- same day, and the page can say it.
CREATE TABLE x_looked (
  company_id INTEGER PRIMARY KEY REFERENCES company(id) ON DELETE CASCADE,
  at TEXT NOT NULL,
  why TEXT NOT NULL DEFAULT ''
) WITHOUT ROWID;
