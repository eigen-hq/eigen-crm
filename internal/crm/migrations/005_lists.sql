-- Most people have two numbers: the desk and the one in their pocket.
ALTER TABLE person ADD COLUMN mobile TEXT NOT NULL DEFAULT '';
CREATE INDEX person_name ON person(name COLLATE NOCASE);
-- What a model made of a list or a card, by its content: looked at twice it is the same, and a yes gets
-- what was shown. It goes once it was taken in, or after a few days.
CREATE TABLE x_list (
  key TEXT PRIMARY KEY,
  saw TEXT NOT NULL,
  at TEXT NOT NULL
);
-- Taking back a list of thousands looks for what hangs on each of them.
CREATE INDEX fact_person ON fact(person_id) WHERE person_id IS NOT NULL;
CREATE INDEX fact_moment ON fact(moment_id) WHERE moment_id IS NOT NULL;
CREATE INDEX promise_person ON promise(person_id) WHERE person_id IS NOT NULL;
CREATE INDEX promise_moment ON promise(moment_id) WHERE moment_id IS NOT NULL;
CREATE INDEX alias_company ON alias(company_id);
CREATE INDEX prospect_company ON prospect(company_id) WHERE company_id IS NOT NULL;
