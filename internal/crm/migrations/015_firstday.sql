-- When the first look through a mailbox was over: everything in it sorted, read and prepared.
-- Until then a page says what is still under way instead of "all done".
ALTER TABLE x_box ADD COLUMN through TEXT NOT NULL DEFAULT '';
UPDATE x_box SET through=looked_at WHERE state<>'first';
-- Who may open a file is asked by where it stands: the few entries that have one, without reading all.
CREATE INDEX moment_files ON moment(id) WHERE files<>'[]';
