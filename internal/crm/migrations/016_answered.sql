-- What asked for a prepared step, by keys such as wrote:12. A no or a "done" to the card answers these: they do not
-- ask again until something new happens and makes a new key.
CREATE TABLE x_why (
  proposal_id INTEGER NOT NULL REFERENCES proposal(id) ON DELETE CASCADE,
  key TEXT NOT NULL,
  PRIMARY KEY (proposal_id, key)
) WITHOUT ROWID;
