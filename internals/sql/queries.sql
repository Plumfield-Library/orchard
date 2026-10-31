-- name: ListBooks :many
SELECT
  *
FROM
  books
ORDER BY
  name;

-- name: GetPatron :one
SELECT
  id,
  first_name,
  last_name,
  can_checkout,
  can_place_holds
FROM
  patrons
WHERE
  email = ?
LIMIT
  1;

-- name: FetchAllHolds :many
SELECT
  b.*,
  h.placed_at,
  h.expires_at
FROM
  patrons p
  JOIN holds h ON h.patron_id = p.id
  JOIN books b ON b.id = h.book_id
WHERE
  p.email = ?
ORDER BY
  h.placed_at;

-- name: CreateBook :one
INSERT INTO
  books (title, authors, description, book_review)
VALUES
  (?, ?, ?, ?)
RETURNING
  id;

-- name: CreateCopy :one
INSERT INTO
  copies (branch, format, book)
VALUES
  (?, ?, ?)
RETURNING
  id;

-- name: ListCopiesForBook :many
SELECT
  *
FROM
  copies
WHERE
  book = ?;

-- name: UpdateCopy :execresult
UPDATE copies
SET
  status = ?,
  barcode = ?,
  branch = ?
WHERE
  id = ?;

-- name: CreatePatron :execresult
INSERT INTO
  patrons (
    first_name,
    last_name,
    can_checkout,
    can_place_holds,
    email
  )
VALUES
  (?, ?, ?, ?, ?);

-- name: FreezePatron :execresult
UPDATE patrons
SET
  can_checkout = 0,
  can_place_holds = 0
WHERE
  id = ?;

-- name: DeletePatron :execresult
DELETE FROM patrons
WHERE
  id = ?;

-- name: CheckIfBookExists :one
SELECT
  EXISTS (
    SELECT
      1
    FROM
      books
    WHERE
      id = ?
  );
