-- What stays out, as hashes nobody can be read out of. Addresses whose people said no to being approached
-- and are gone from here since: one that comes back is told apart by it, and the no still holds. And mails
-- that do not belong here: looking through a mailbox once more does not bring them back.
CREATE TABLE x_never (
  hash TEXT PRIMARY KEY,
  at TEXT NOT NULL
);
-- A mailbox that does not let us in is asked less and less often: each try too many can lock it.
ALTER TABLE x_box ADD COLUMN tries INTEGER NOT NULL DEFAULT 0;
ALTER TABLE x_box ADD COLUMN next_at TEXT NOT NULL DEFAULT '';
-- What stands below a mail is found too: often the company's full name stands nowhere else.
DROP TRIGGER moment_find_i;
DROP TRIGGER moment_find_u;
CREATE TRIGGER moment_find_i AFTER INSERT ON moment BEGIN INSERT INTO x_find(rowid, title, body) VALUES (new.id, new.title, new.text||char(10)||new.foot); END;
CREATE TRIGGER moment_find_u AFTER UPDATE OF title, text, foot ON moment BEGIN UPDATE x_find SET title=new.title, body=new.text||char(10)||new.foot WHERE rowid=new.id; END;
UPDATE x_find SET body=(SELECT text||char(10)||foot FROM moment WHERE id=x_find.rowid) WHERE rowid IN (SELECT id FROM moment WHERE foot<>'');
