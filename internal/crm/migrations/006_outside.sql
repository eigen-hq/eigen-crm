-- People from outside come in by themselves: through the company's page for enquiries, and by picking a time.

-- What was left on the page or sent by a form of the website, until it is sorted. What is let in becomes a
-- moment and is emptied here. All of it goes after 30 days. Nothing of the sender's device is kept.
CREATE TABLE x_enquiry (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  -- new. in: a moment of a customer now. other: no customer, such as an applicant. out: advertising.
  state TEXT NOT NULL DEFAULT 'new',
  why TEXT NOT NULL DEFAULT '',
  name TEXT NOT NULL DEFAULT '',
  mail TEXT NOT NULL DEFAULT '',
  phone TEXT NOT NULL DEFAULT '',
  text TEXT NOT NULL DEFAULT '',
  lang TEXT NOT NULL DEFAULT '',
  -- Hashes of the words alone and of words and sender: the same once more is not taken in twice.
  words TEXT NOT NULL,
  same TEXT NOT NULL,
  at TEXT NOT NULL
);
CREATE INDEX x_enquiry_words ON x_enquiry(words);
CREATE INDEX x_enquiry_at ON x_enquiry(at);

-- When people from outside may pick a time with someone here, and the name in their link.
CREATE TABLE hours (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  sub TEXT NOT NULL UNIQUE,
  slug TEXT NOT NULL UNIQUE,
  shut INTEGER NOT NULL DEFAULT 0,
  -- Stretches of a week, in the company's time zone: [{"day":1,"from":"09:00","to":"17:00"}].
  week TEXT NOT NULL,
  -- Days off, the last one too: [{"from":"2026-08-03","to":"2026-08-14"}].
  away TEXT NOT NULL DEFAULT '[]',
  minutes INTEGER NOT NULL DEFAULT 30,
  gap INTEGER NOT NULL DEFAULT 15,
  notice INTEGER NOT NULL DEFAULT 4,
  ahead INTEGER NOT NULL DEFAULT 14,
  place TEXT NOT NULL DEFAULT '',
  at TEXT NOT NULL
);

-- A time somebody picked: what their link opens and what their calendar knows it by.
CREATE TABLE x_booked (
  moment_id INTEGER PRIMARY KEY,
  sub TEXT NOT NULL,
  hash TEXT NOT NULL UNIQUE,
  secret TEXT NOT NULL,
  uid TEXT NOT NULL,
  seq INTEGER NOT NULL DEFAULT 0,
  mail TEXT NOT NULL,
  lang TEXT NOT NULL,
  zone TEXT NOT NULL,
  at TEXT NOT NULL
);
CREATE INDEX x_booked_mail ON x_booked(mail);
