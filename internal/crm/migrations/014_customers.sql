-- Somebody is away: their customers come back, on a day or when they are back. Before, only a last day said so.
ALTER TABLE handover ADD COLUMN away INTEGER NOT NULL DEFAULT 0;
UPDATE handover SET away=1 WHERE until<>'';
-- For good to several colleagues: who they are. Who gets whom is worked out on the day.
ALTER TABLE handover ADD COLUMN among TEXT NOT NULL DEFAULT '[]';

-- Since when somebody no longer works there. Nobody writes to them, and what was said stays.
ALTER TABLE person ADD COLUMN left_on TEXT NOT NULL DEFAULT '';
