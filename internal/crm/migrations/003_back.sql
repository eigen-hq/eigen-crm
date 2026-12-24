-- A mail of ours that did not arrive: whom it did not reach, and why.
ALTER TABLE moment ADD COLUMN back TEXT NOT NULL DEFAULT 'null';
