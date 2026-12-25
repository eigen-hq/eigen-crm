-- The days of the people who talk to customers, alone and as a team.

-- Someone looks after a colleague's customers: for a while, or from now on.
CREATE TABLE handover (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  from_sub TEXT NOT NULL DEFAULT '',
  to_sub TEXT NOT NULL,
  -- One company. NULL: all of that colleague's customers.
  company_id INTEGER REFERENCES company(id) ON DELETE CASCADE,
  -- The first and the last day. No last day: for good.
  start TEXT NOT NULL,
  until TEXT NOT NULL DEFAULT '',
  -- planned, on or over.
  state TEXT NOT NULL,
  by_sub TEXT NOT NULL DEFAULT '',
  at TEXT NOT NULL
);
-- What went along, so that exactly this comes back: company/12, promise/4, moment/9.
CREATE TABLE handed (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  handover_id INTEGER NOT NULL REFERENCES handover(id) ON DELETE CASCADE,
  ref TEXT NOT NULL,
  UNIQUE (handover_id, ref)
);

-- What decided a deal, in a word or two that other deals share, and the sentence that proves it.
ALTER TABLE deal ADD COLUMN reason TEXT NOT NULL DEFAULT '';
ALTER TABLE deal ADD COLUMN reason_quote TEXT NOT NULL DEFAULT '';
ALTER TABLE deal ADD COLUMN reason_moment INTEGER REFERENCES moment(id) ON DELETE SET NULL;

-- Which stage a deal reached when: chances are learned from it, and what moved lately. It follows
-- the deal by itself. What an undo takes back is no history: whatever lies after stage_at goes.
CREATE TABLE x_step (
  deal_id INTEGER NOT NULL,
  at TEXT NOT NULL,
  stage TEXT NOT NULL,
  PRIMARY KEY (deal_id, at)
);
INSERT INTO x_step SELECT id, stage_at, stage FROM deal;
CREATE TRIGGER deal_step_i AFTER INSERT ON deal BEGIN INSERT OR IGNORE INTO x_step VALUES (new.id, new.stage_at, new.stage); END;
CREATE TRIGGER deal_step_u AFTER UPDATE OF stage, stage_at ON deal BEGIN
  DELETE FROM x_step WHERE deal_id=new.id AND at>new.stage_at;
  INSERT OR IGNORE INTO x_step VALUES (new.id, new.stage_at, new.stage);
END;
CREATE TRIGGER deal_step_d AFTER DELETE ON deal WHEN (SELECT forget FROM kit_now) = 1 BEGIN DELETE FROM x_step WHERE deal_id=old.id; END;
