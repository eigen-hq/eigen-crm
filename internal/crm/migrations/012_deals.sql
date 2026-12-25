-- How long what was won runs. Without an end it runs on.
ALTER TABLE deal ADD COLUMN runs_until TEXT NOT NULL DEFAULT '';
-- How long before the end somebody has to say so: 3 months, 6 weeks, 14 days.
ALTER TABLE deal ADD COLUMN notice TEXT NOT NULL DEFAULT '';
-- By so many months it goes on by itself; 0: it ends.
ALTER TABLE deal ADD COLUMN renews INTEGER NOT NULL DEFAULT 0;
-- The sentence that says so, and where it stands.
ALTER TABLE deal ADD COLUMN terms_quote TEXT NOT NULL DEFAULT '';
ALTER TABLE deal ADD COLUMN terms_moment INTEGER REFERENCES moment(id) ON DELETE SET NULL;
-- Why they stopped, in a word or two others share. That it was won once stays.
ALTER TABLE deal ADD COLUMN left_why TEXT NOT NULL DEFAULT '';

-- What customers have now. Whoever has one of these is a customer.
CREATE VIEW running AS SELECT * FROM deal WHERE stage='won' AND (runs_until='' OR renews>0 OR runs_until>=date('now'));
-- What they pay in all: what comes again and again, and only without that what came once.
CREATE VIEW customer AS SELECT company_id,
    CASE WHEN count(DISTINCT nullif(per,'once'))>1 THEN 'year' ELSE coalesce(max(nullif(per,'once')),'once') END AS per,
    CASE count(DISTINCT nullif(per,'once')) WHEN 0 THEN sum(amount) WHEN 1 THEN sum(CASE WHEN per<>'once' THEN amount END) ELSE sum(CASE per WHEN 'month' THEN 12*amount WHEN 'year' THEN amount END) END AS amount
  FROM running GROUP BY company_id;

-- What they want to win in a quarter (2027-Q1), all of them or one of them.
CREATE TABLE goal (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  quarter TEXT NOT NULL,
  owner TEXT NOT NULL DEFAULT '',
  amount INTEGER NOT NULL,
  -- year: what comes every year. once: what comes one time.
  per TEXT NOT NULL DEFAULT 'year',
  UNIQUE (quarter, owner)
);

-- What was expected at the start of a month: the deals that were to be decided in it, as they stood then.
CREATE TABLE x_forecast (
  month TEXT NOT NULL,
  deal_id INTEGER NOT NULL,
  amount INTEGER NOT NULL,
  per TEXT NOT NULL,
  percent INTEGER NOT NULL,
  PRIMARY KEY (month, deal_id)
) WITHOUT ROWID;

-- How they came to us, with the sentence that says so. source is only how the entry got in.
ALTER TABLE company ADD COLUMN came TEXT NOT NULL DEFAULT '';
ALTER TABLE company ADD COLUMN came_quote TEXT NOT NULL DEFAULT '';
ALTER TABLE company ADD COLUMN came_moment INTEGER REFERENCES moment(id) ON DELETE SET NULL;
UPDATE company SET came=source, source='' WHERE source NOT IN ('','mail','search','website','Visitenkarte','Business card') AND source NOT LIKE 'Liste: %' AND source NOT LIKE 'List: %';
