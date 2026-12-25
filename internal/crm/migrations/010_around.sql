-- The offer somebody wrote for a deal in another app, such as erp/document/12, and who did. How it
-- stands there is not kept: it is asked when someone looks.
ALTER TABLE deal ADD COLUMN doc TEXT NOT NULL DEFAULT '';
ALTER TABLE deal ADD COLUMN doc_by TEXT NOT NULL DEFAULT '';

-- When a company's website was read, once: read, closed (it asks programs to stay away) or none
-- (nobody answers there). found is which page each field came from.
CREATE TABLE x_site (
  company_id INTEGER PRIMARY KEY REFERENCES company(id) ON DELETE CASCADE,
  state TEXT NOT NULL,
  found TEXT NOT NULL DEFAULT '{}',
  at TEXT NOT NULL
);
CREATE INDEX x_site_at ON x_site(at);

-- How far a deal went along with an offer, each step once: whoever takes it back has the last word.
CREATE TABLE x_offer (
  deal_id INTEGER NOT NULL REFERENCES deal(id) ON DELETE CASCADE,
  doc TEXT NOT NULL,
  state TEXT NOT NULL,
  PRIMARY KEY (deal_id, doc, state)
) WITHOUT ROWID;
