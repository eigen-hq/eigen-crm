-- The people and companies one does business with, what was said with them,
-- and what follows from it. Times are UTC, days are days, amounts are cents.

CREATE TABLE company (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  -- The part after the @, by which a mail finds its company. Empty for people with an address at a big mail provider.
  domain TEXT NOT NULL DEFAULT '',
  website TEXT NOT NULL DEFAULT '',
  about TEXT NOT NULL DEFAULT '',
  industry TEXT NOT NULL DEFAULT '',
  size TEXT NOT NULL DEFAULT '',
  street TEXT NOT NULL DEFAULT '',
  zip TEXT NOT NULL DEFAULT '',
  city TEXT NOT NULL DEFAULT '',
  country TEXT NOT NULL DEFAULT '',
  phone TEXT NOT NULL DEFAULT '',
  vat TEXT NOT NULL DEFAULT '',
  billing_mail TEXT NOT NULL DEFAULT '',
  -- One person rather than a company: a freelancer, a sole trader. The law protects them like a private person.
  sole INTEGER NOT NULL DEFAULT 0,
  owner TEXT NOT NULL DEFAULT '',
  -- Where things stand, in two or three sentences, written anew after every moment.
  standing TEXT NOT NULL DEFAULT '',
  standing_at TEXT NOT NULL DEFAULT '',
  mood TEXT NOT NULL DEFAULT '',
  mood_why TEXT NOT NULL DEFAULT '',
  -- The fields a person set by hand. The AI never writes over them.
  fixed TEXT NOT NULL DEFAULT '[]',
  source TEXT NOT NULL DEFAULT '',
  at TEXT NOT NULL
);
CREATE UNIQUE INDEX company_domain ON company(domain) WHERE domain <> '';
CREATE INDEX company_name ON company(name COLLATE NOCASE);

-- Further domains of a company, such as those of another entry merged into it.
CREATE TABLE alias (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  company_id INTEGER NOT NULL REFERENCES company(id) ON DELETE CASCADE,
  domain TEXT NOT NULL UNIQUE
);

CREATE TABLE person (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  company_id INTEGER REFERENCES company(id),
  name TEXT NOT NULL,
  role TEXT NOT NULL DEFAULT '',
  phone TEXT NOT NULL DEFAULT '',
  about TEXT NOT NULL DEFAULT '',
  lang TEXT NOT NULL DEFAULT '',
  -- Their yes to being written to with offers, since when and how it was given; and their no.
  consent_at TEXT NOT NULL DEFAULT '',
  consent_how TEXT NOT NULL DEFAULT '',
  objected_at TEXT NOT NULL DEFAULT '',
  fixed TEXT NOT NULL DEFAULT '[]',
  at TEXT NOT NULL
);
CREATE INDEX person_company ON person(company_id);

CREATE TABLE address (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  person_id INTEGER NOT NULL REFERENCES person(id) ON DELETE CASCADE,
  mail TEXT NOT NULL UNIQUE
);
CREATE INDEX address_person ON address(person_id);

CREATE TABLE deal (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  company_id INTEGER NOT NULL REFERENCES company(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  stage TEXT NOT NULL,
  amount INTEGER,
  -- once, month or year: what the amount is per.
  per TEXT NOT NULL DEFAULT 'once',
  close_on TEXT NOT NULL DEFAULT '',
  why TEXT NOT NULL DEFAULT '',
  -- Resting: nothing to do before this day.
  rest_until TEXT NOT NULL DEFAULT '',
  stage_at TEXT NOT NULL,
  fixed TEXT NOT NULL DEFAULT '[]',
  at TEXT NOT NULL
);
CREATE INDEX deal_company ON deal(company_id);
CREATE INDEX deal_stage ON deal(stage);

-- A thing that happened between them and us: a mail, a call, a meeting, a note.
CREATE TABLE moment (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  company_id INTEGER REFERENCES company(id) ON DELETE CASCADE,
  kind TEXT NOT NULL,
  -- them: from them to us. us: from us to them. both: a talk, a meeting. none: a note of our own.
  dir TEXT NOT NULL,
  at TEXT NOT NULL,
  end_at TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL DEFAULT '',
  text TEXT NOT NULL DEFAULT '',
  -- What it comes down to, in one line.
  gist TEXT NOT NULL DEFAULT '',
  place TEXT NOT NULL DEFAULT '',
  -- Where it comes from, once: mail:<message id>, ics:<uid>.
  source TEXT UNIQUE,
  thread TEXT NOT NULL DEFAULT '',
  -- From whom and to whom, as the mail says it.
  heads TEXT NOT NULL DEFAULT '{}',
  files TEXT NOT NULL DEFAULT '[]',
  mailbox_id INTEGER,
  by_sub TEXT NOT NULL DEFAULT '',
  -- here. leaving: a mail that goes out in a moment. sent. off: a meeting called off.
  state TEXT NOT NULL DEFAULT 'here'
);
CREATE INDEX moment_company ON moment(company_id, at);
CREATE INDEX moment_thread ON moment(thread) WHERE thread <> '';
-- What the AI has read already.
CREATE TABLE x_read (moment_id INTEGER PRIMARY KEY);
-- A mail that has left the house stays: nobody can call it back.
CREATE TRIGGER moment_sent BEFORE DELETE ON moment WHEN old.state = 'sent' AND (SELECT forget FROM kit_now) = 0
  AND (SELECT count(*) FROM x_letgo WHERE moment_id = old.id) = 0
BEGIN SELECT RAISE(ABORT, 'a sent mail stays'); END;
-- Sent mails a person takes out of the CRM after all.
CREATE TABLE x_letgo (moment_id INTEGER PRIMARY KEY);

CREATE TABLE moment_person (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  moment_id INTEGER NOT NULL REFERENCES moment(id) ON DELETE CASCADE,
  person_id INTEGER NOT NULL REFERENCES person(id) ON DELETE CASCADE,
  UNIQUE (moment_id, person_id)
);
CREATE INDEX moment_person_person ON moment_person(person_id);

-- Something we know about them, in free words, with the sentence that proves it.
CREATE TABLE fact (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  company_id INTEGER NOT NULL REFERENCES company(id) ON DELETE CASCADE,
  person_id INTEGER REFERENCES person(id) ON DELETE CASCADE,
  -- The question of ours it answers, if one asked for it.
  question_id INTEGER REFERENCES question(id) ON DELETE CASCADE,
  key TEXT NOT NULL,
  value TEXT NOT NULL,
  quote TEXT NOT NULL DEFAULT '',
  moment_id INTEGER REFERENCES moment(id) ON DELETE CASCADE,
  url TEXT NOT NULL DEFAULT '',
  by_sub TEXT NOT NULL DEFAULT '',
  -- A newer fact took its place.
  old INTEGER NOT NULL DEFAULT 0,
  at TEXT NOT NULL
);
CREATE INDEX fact_company ON fact(company_id, old);
CREATE INDEX fact_question ON fact(question_id) WHERE question_id IS NOT NULL;

-- What we or they said they would do.
CREATE TABLE promise (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  company_id INTEGER NOT NULL REFERENCES company(id) ON DELETE CASCADE,
  person_id INTEGER REFERENCES person(id) ON DELETE SET NULL,
  moment_id INTEGER REFERENCES moment(id) ON DELETE CASCADE,
  ours INTEGER NOT NULL,
  text TEXT NOT NULL,
  due TEXT NOT NULL DEFAULT '',
  quote TEXT NOT NULL DEFAULT '',
  owner TEXT NOT NULL DEFAULT '',
  -- open, kept or dropped.
  state TEXT NOT NULL DEFAULT 'open',
  done_at TEXT NOT NULL DEFAULT '',
  at TEXT NOT NULL
);
CREATE INDEX promise_company ON promise(company_id, state);
CREATE INDEX promise_due ON promise(state, due);

-- What one wants to know of every company. The AI answers it from what was said.
CREATE TABLE question (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  text TEXT NOT NULL,
  short TEXT NOT NULL,
  by_sub TEXT NOT NULL DEFAULT '',
  at TEXT NOT NULL
);

-- Looking for new customers: whom, in one's own words, and who was found.
CREATE TABLE search (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  text TEXT NOT NULL,
  title TEXT NOT NULL DEFAULT '',
  -- looking, waiting (for a yes or no to what was found), paused.
  state TEXT NOT NULL DEFAULT 'looking',
  -- What the search says about itself: how it goes about it, or why it stopped.
  note TEXT NOT NULL DEFAULT '',
  by_sub TEXT NOT NULL DEFAULT '',
  at TEXT NOT NULL
);
CREATE TABLE prospect (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  search_id INTEGER NOT NULL REFERENCES search(id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  domain TEXT NOT NULL,
  url TEXT NOT NULL DEFAULT '',
  about TEXT NOT NULL DEFAULT '',
  why TEXT NOT NULL DEFAULT '',
  -- What on their page made us think so.
  quote TEXT NOT NULL DEFAULT '',
  city TEXT NOT NULL DEFAULT '',
  country TEXT NOT NULL DEFAULT '',
  street TEXT NOT NULL DEFAULT '',
  zip TEXT NOT NULL DEFAULT '',
  phone TEXT NOT NULL DEFAULT '',
  mail TEXT NOT NULL DEFAULT '',
  person TEXT NOT NULL DEFAULT '',
  sole INTEGER NOT NULL DEFAULT 0,
  fit INTEGER NOT NULL DEFAULT 0,
  -- new, yes or no.
  state TEXT NOT NULL DEFAULT 'new',
  reason TEXT NOT NULL DEFAULT '',
  company_id INTEGER REFERENCES company(id) ON DELETE SET NULL,
  at TEXT NOT NULL,
  UNIQUE (search_id, domain)
);

CREATE TABLE mailbox (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  -- cell: the person's own mailbox in the cell. shared: one of the cell's shared ones. other: any other provider.
  kind TEXT NOT NULL,
  address TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL DEFAULT '',
  sub TEXT NOT NULL,
  imap TEXT NOT NULL DEFAULT '{}',
  smtp TEXT NOT NULL DEFAULT '{}',
  since TEXT NOT NULL,
  at TEXT NOT NULL
);

-- What a person said an address is to us. It counts more than the AI's guess.
CREATE TABLE judged (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  key TEXT NOT NULL UNIQUE,
  is_a TEXT NOT NULL,
  at TEXT NOT NULL
);

-- The state of the machinery: not part of the log.
CREATE TABLE x_box (
  mailbox_id INTEGER PRIMARY KEY,
  secret TEXT NOT NULL DEFAULT '',
  places TEXT NOT NULL DEFAULT '{}',
  -- first: reading what is there. on. trouble: it does not let us in or does not answer.
  state TEXT NOT NULL DEFAULT 'first',
  fault TEXT NOT NULL DEFAULT '',
  seen INTEGER NOT NULL DEFAULT 0,
  looked_at TEXT NOT NULL DEFAULT ''
);
-- What an address outside is to us, by its domain or itself: relation, other
-- (a supplier, an office) or private, as the AI judged it.
CREATE TABLE x_who (
  key TEXT PRIMARY KEY,
  is_a TEXT NOT NULL,
  why TEXT NOT NULL DEFAULT '',
  at TEXT NOT NULL
);
-- Mails of an address nobody has judged yet, taken apart. They go when it is judged.
CREATE TABLE x_wait (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  key TEXT NOT NULL,
  mailbox_id INTEGER NOT NULL,
  message_id TEXT NOT NULL UNIQUE,
  mail TEXT NOT NULL,
  dir TEXT NOT NULL,
  at TEXT NOT NULL
);
CREATE INDEX x_wait_key ON x_wait(key);

-- Everything that was said, to find it by any part of a word.
CREATE VIRTUAL TABLE x_find USING fts5(title, body, tokenize = 'trigram remove_diacritics 1');
CREATE TRIGGER moment_find_i AFTER INSERT ON moment BEGIN INSERT INTO x_find(rowid, title, body) VALUES (new.id, new.title, new.text); END;
CREATE TRIGGER moment_find_u AFTER UPDATE OF title, text ON moment BEGIN UPDATE x_find SET title=new.title, body=new.text WHERE rowid=new.id; END;
CREATE TRIGGER moment_find_d AFTER DELETE ON moment BEGIN DELETE FROM x_find WHERE rowid=old.id; END;
