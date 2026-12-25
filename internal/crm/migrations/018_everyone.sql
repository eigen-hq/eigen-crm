-- A mailbox of the whole company, such as info@: everybody here writes from it, whoever connected it.
ALTER TABLE mailbox ADD COLUMN everyone INTEGER NOT NULL DEFAULT 0;
UPDATE mailbox SET everyone=1 WHERE kind='shared';
