-- When the first look through a mailbox was over: everything in it sorted, read and prepared.
-- Until then a page says what is still under way instead of "all done".
ALTER TABLE x_box ADD COLUMN through TEXT NOT NULL DEFAULT '';
UPDATE x_box SET through=looked_at WHERE state<>'first';
