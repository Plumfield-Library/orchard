CREATE TABLE IF NOT EXISTS book_series (
  book INTEGER NOT NULL,
  series INTEGER NOT NULL,
  series_number INTEGER,
  PRIMARY KEY (book, series),
  FOREIGN KEY (book) REFERENCES books (id),
  FOREIGN KEY (series) REFERENCES series (id)
);

CREATE TABLE IF NOT EXISTS books (
  id INTEGER PRIMARY KEY NOT NULL,
  title TEXT NOT NULL,
  authors TEXT,
  description TEXT,
  book_review TEXT,
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  collection INTEGER NOT NULL,
  FOREIGN KEY (collection) REFERENCES collections (id)
);

CREATE TABLE IF NOT EXISTS branch_collections (
  branch INTEGER NOT NULL,
  collection INTEGER NOT NULL,
  PRIMARY KEY (branch, collection),
  FOREIGN KEY (branch) REFERENCES branches (id),
  FOREIGN KEY (collection) REFERENCES collections (id)
);

CREATE TABLE IF NOT EXISTS branch_patrons (
  branch INTEGER NOT NULL,
  patron INTEGER NOT NULL,
  PRIMARY KEY (branch, patron),
  FOREIGN KEY (patron) REFERENCES patrons (id),
  FOREIGN KEY (branch) REFERENCES branches (id)
);

CREATE TABLE IF NOT EXISTS branches (id INTEGER PRIMARY KEY NOT NULL);

CREATE TABLE IF NOT EXISTS checkouts (
  placed_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  expires_at TEXT NOT NULL,
  returned_at TEXT,
  id INTEGER PRIMARY KEY NOT NULL,
  copy_id INTEGER NOT NULL,
  patron_id INTEGER NOT NULL,
  FOREIGN KEY (copy_id) REFERENCES copies (id),
  FOREIGN KEY (patron_id) REFERENCES patrons (id)
);

CREATE TABLE IF NOT EXISTS class_registration (
  id INTEGER NOT NULL,
  student_name TEXT NOT NULL,
  class INTEGER NOT NULL,
  patron INTEGER NOT NULL,
  PRIMARY KEY (id),
  FOREIGN KEY (class) REFERENCES classes (id),
  FOREIGN KEY (patron) REFERENCES patrons (id)
);

CREATE TABLE IF NOT EXISTS classes (
  id INTEGER PRIMARY KEY NOT NULL,
  title TEXT NOT NULL,
  capacity INTEGER NOT NULL,
  active BOOLEAN NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS collections (
  id INTEGER PRIMARY KEY NOT NULL,
  name TEXT NOT NULL UNIQUE,
  lending BOOLEAN NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS copies (
  id INTEGER PRIMARY KEY NOT NULL,
  barcode TEXT UNIQUE,
  format TEXT NOT NULL DEFAULT 'hardcover',
  book INTEGER NOT NULL,
  call_number TEXT,
  last_inventoried TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  status TEXT NOT NULL DEFAULT 'present',
  collection INTEGER NOT NULL,
  FOREIGN KEY (book) REFERENCES books (id),
  FOREIGN KEY (collection) REFERENCES collections (id)
);

CREATE TABLE IF NOT EXISTS holds (
  placed_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  expires_at TEXT NOT NULL,
  patron_id INTEGER NOT NULL,
  book_id INTEGER NOT NULL,
  id INTEGER PRIMARY KEY NOT NULL,
  FOREIGN KEY (book_id) REFERENCES books (id),
  FOREIGN KEY (patron_id) REFERENCES patrons (id)
);

CREATE TABLE IF NOT EXISTS patrons (
  id INTEGER PRIMARY KEY NOT NULL,
  first_name TEXT NOT NULL,
  last_name TEXT NOT NULL,
  can_checkout BOOLEAN NOT NULL DEFAULT 1,
  can_place_holds BOOLEAN NOT NULL DEFAULT 1,
  email TEXT NOT NULL UNIQUE,
  CHECK (email = lower(email)),
  CHECK (email = trim(email))
);

CREATE TABLE IF NOT EXISTS series (
  id INTEGER PRIMARY KEY NOT NULL,
  title TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS tags (
  id INTEGER PRIMARY KEY NOT NULL,
  name TEXT NOT NULL UNIQUE
);

CREATE TABLE IF NOT EXISTS tags_books (
  tag INTEGER NOT NULL,
  book INTEGER NOT NULL,
  PRIMARY KEY (tag, book),
  FOREIGN KEY (book) REFERENCES books (id),
  FOREIGN KEY (tag) REFERENCES tags (id)
);
