-- One message to many customers: what it says, who gets it in which words, and how far it is.
CREATE TABLE many (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  title TEXT NOT NULL,
  -- What the person asked for, in their words, and whom they meant.
  said TEXT NOT NULL DEFAULT '',
  whom TEXT NOT NULL DEFAULT '',
  -- news (about what already runs between us), offer (our own things) or other. The law asks.
  about TEXT NOT NULL,
  why TEXT NOT NULL DEFAULT '',
  -- What differs from customer to customer, if somebody asked for it.
  varies TEXT NOT NULL DEFAULT '',
  -- The text once for each way of speaking: {"du":{"subject":"","text":""},"sie":…,"en":…}
  texts TEXT NOT NULL DEFAULT '{}',
  -- What goes along with each of them: [{"id":1,"name":"","mime":""}]
  files TEXT NOT NULL DEFAULT '[]',
  -- What sends it, once somebody said yes.
  mailbox_id INTEGER,
  -- draft, going, held (the provider said stop), stopped (a person did) or done.
  state TEXT NOT NULL DEFAULT 'draft',
  -- Why it waits or stands still, as people read it, and how often in a row that was so.
  fault TEXT NOT NULL DEFAULT '',
  waits INTEGER NOT NULL DEFAULT 0,
  -- Goes up with every change, so a yes counts for what was seen.
  version INTEGER NOT NULL DEFAULT 1,
  by_sub TEXT NOT NULL DEFAULT '',
  at TEXT NOT NULL,
  started_at TEXT NOT NULL DEFAULT '',
  done_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE many_to (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  many_id INTEGER NOT NULL REFERENCES many(id) ON DELETE CASCADE,
  company_id INTEGER NOT NULL REFERENCES company(id) ON DELETE CASCADE,
  person_id INTEGER REFERENCES person(id) ON DELETE CASCADE,
  mail TEXT NOT NULL DEFAULT '',
  -- du, sie or en, how the mail greets them, and the day of the mail it was learned from.
  way TEXT NOT NULL DEFAULT '',
  hello TEXT NOT NULL DEFAULT '',
  learned TEXT NOT NULL DEFAULT '',
  -- 1: a person said how to speak to them. That holds for the next message too.
  fixed INTEGER NOT NULL DEFAULT 0,
  -- Why they do not get it: a rule's word, or out when a person took them out.
  no TEXT NOT NULL DEFAULT '',
  -- A sentence only for them, with what it rests on, and a mail only for them.
  more TEXT NOT NULL DEFAULT '',
  quote TEXT NOT NULL DEFAULT '',
  own_subject TEXT NOT NULL DEFAULT '',
  own_text TEXT NOT NULL DEFAULT '',
  -- empty: waits. sending: handed over right now. sent. unsure: the line broke while it went out. refused.
  state TEXT NOT NULL DEFAULT '',
  mail_id TEXT NOT NULL DEFAULT '',
  moment_id INTEGER REFERENCES moment(id) ON DELETE SET NULL,
  -- The link to object with, as a hash.
  stop TEXT NOT NULL DEFAULT '',
  at TEXT NOT NULL DEFAULT ''
);
CREATE INDEX many_to_company ON many_to(company_id);
CREATE INDEX many_to_mail ON many_to(mail_id) WHERE mail_id <> '';
-- Nobody gets it twice.
CREATE UNIQUE INDEX many_to_once ON many_to(many_id, mail) WHERE mail <> '' AND no = '';
-- Once the first is out, the yes can be stopped but no longer taken back.
CREATE TRIGGER many_out BEFORE UPDATE OF state ON many WHEN new.state = 'draft' AND old.state <> 'draft'
  AND EXISTS (SELECT 1 FROM many_to WHERE many_id = old.id AND state <> '')
BEGIN SELECT RAISE(ABORT, 'some of it is out'); END;
