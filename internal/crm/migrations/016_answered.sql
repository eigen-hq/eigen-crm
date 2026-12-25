-- What asked for a prepared step, by keys such as wrote:12. A no or a "done" to the card answers these: they do not
-- ask again until something new happens and makes a new key.
CREATE TABLE x_why (
  proposal_id INTEGER NOT NULL REFERENCES proposal(id) ON DELETE CASCADE,
  key TEXT NOT NULL,
  PRIMARY KEY (proposal_id, key)
) WITHOUT ROWID;

-- The act in which it was read, so that an undo of the text reaches what the reading changed.
ALTER TABLE x_taken ADD COLUMN act INTEGER NOT NULL DEFAULT 0;
CREATE INDEX x_taken_act ON x_taken(act) WHERE act<>0;
