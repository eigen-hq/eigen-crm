-- What stands in the files that come with a mail, and the papers of our own that go out again and again.

-- What a file says, once per mail it came with. Its words are found like those of the mail, and go with it.
CREATE TABLE x_words (
  moment_id INTEGER NOT NULL,
  file_id INTEGER NOT NULL,
  name TEXT NOT NULL DEFAULT '',
  -- read: its own words. seen: a scan or a photo, a model wrote down what stands on it. skip: nothing to read, such as a logo.
  -- Else why nobody knows what stands in it: locked, broken, big, strange (a format nobody reads), blind (no model that sees), many (too many came at once).
  state TEXT NOT NULL,
  text TEXT NOT NULL DEFAULT '',
  -- What a picture shows, in a sentence of the model.
  shows TEXT NOT NULL DEFAULT '',
  -- Where it asks for a signature: 1 there is one, 0 the place is empty. NULL: it asks for none.
  signed INTEGER,
  PRIMARY KEY (moment_id, file_id)
);
CREATE INDEX x_words_file ON x_words(file_id);
-- Files of a mail whose sender nobody has judged yet: they come in with it, or go with it.
CREATE TABLE x_held (
  message_id TEXT NOT NULL,
  n INTEGER NOT NULL,
  file_id INTEGER NOT NULL,
  PRIMARY KEY (message_id, n)
);
-- Mails without a word of their own were never read, whatever came with them. The old ones stay as they are.
INSERT OR IGNORE INTO x_read SELECT id FROM moment WHERE text='' AND files LIKE '%"id":%';

-- In which file the sentence stands that proves it. NULL: in the mail itself.
ALTER TABLE fact ADD COLUMN file_id INTEGER;
ALTER TABLE promise ADD COLUMN file_id INTEGER;

DROP TRIGGER moment_find_i;
DROP TRIGGER moment_find_u;
CREATE TRIGGER moment_find_i AFTER INSERT ON moment BEGIN
  INSERT INTO x_find(rowid, title, body) VALUES (new.id, new.title, new.text||char(10)||new.foot||coalesce((SELECT group_concat(char(10)||name||char(10)||shows||char(10)||text, '') FROM x_words WHERE moment_id=new.id), ''));
END;
CREATE TRIGGER moment_find_u AFTER UPDATE OF title, text, foot ON moment BEGIN
  UPDATE x_find SET title=new.title, body=new.text||char(10)||new.foot||coalesce((SELECT group_concat(char(10)||name||char(10)||shows||char(10)||text, '') FROM x_words WHERE moment_id=new.id), '') WHERE rowid=new.id;
END;
CREATE TRIGGER words_find_i AFTER INSERT ON x_words WHEN new.text||new.shows<>'' BEGIN
  UPDATE x_find SET body=(SELECT m.text||char(10)||m.foot FROM moment m WHERE m.id=new.moment_id)||coalesce((SELECT group_concat(char(10)||name||char(10)||shows||char(10)||text, '') FROM x_words WHERE moment_id=new.moment_id), '') WHERE rowid=new.moment_id;
END;
CREATE TRIGGER words_find_d AFTER DELETE ON x_words BEGIN
  UPDATE x_find SET body=(SELECT m.text||char(10)||m.foot FROM moment m WHERE m.id=old.moment_id)||coalesce((SELECT group_concat(char(10)||name||char(10)||shows||char(10)||text, '') FROM x_words WHERE moment_id=old.moment_id), '') WHERE rowid=old.moment_id;
END;

-- Our own papers at hand: the price list, a certificate, the terms. What is about one customer is none.
CREATE TABLE paper (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL,
  -- What it is and what for, in one sentence: by it the right one is found.
  about TEXT NOT NULL DEFAULT '',
  -- It got here because it went to one customer after the other, nobody put it here.
  self INTEGER NOT NULL DEFAULT 0,
  fixed TEXT NOT NULL DEFAULT '[]',
  by_sub TEXT NOT NULL DEFAULT '',
  at TEXT NOT NULL
);
-- Its versions. The last one counts; whoever got an earlier one from us still has that.
CREATE TABLE edition (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  paper_id INTEGER NOT NULL REFERENCES paper(id) ON DELETE CASCADE,
  -- A copy of its own, so that forgetting a customer who got it takes nothing from here.
  file_id INTEGER NOT NULL,
  sha256 TEXT NOT NULL,
  name TEXT NOT NULL,
  at TEXT NOT NULL
);
CREATE INDEX edition_paper ON edition(paper_id);
CREATE INDEX edition_file ON edition(file_id);
-- What was taken up by itself once, or put away by a person: it does not come back by itself.
CREATE TABLE x_shelved (key TEXT PRIMARY KEY);
