-- name: ListBooks :many
SELECT
  *
FROM
  books
ORDER BY
  title;

-- name: GetPatronByEmail :one
SELECT
  *
FROM
  patrons
WHERE
  email = ?
LIMIT
  1;

-- name: GetPatronByID :one
SELECT
  *
FROM
  patrons
WHERE
  id = ?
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

-- name: UpdateCopy :one
UPDATE copies
SET
  status = ?,
  barcode = ?,
  branch = ?
WHERE
  id = ?
RETURNING
  id;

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

-- name: UpdatePatron :execresult
UPDATE patrons
SET -- Note: you can not set a field to null via this query.
  first_name = COALESCE(sqlc.narg ('first_name'), first_name),
  last_name = COALESCE(sqlc.narg ('last_name'), last_name),
  email = COALESCE(sqlc.narg ('email'), email),
  can_checkout = COALESCE(sqlc.narg ('can_checkout'), can_checkout),
  can_place_holds = COALESCE(sqlc.narg ('can_place_holds'), can_place_holds)
WHERE
  id = sqlc.arg ('id');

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

-- name: InventoryCopy :one
UPDATE copies
SET
  last_inventoried = CURRENT_TIMESTAMP,
  status = ?
WHERE
  id = ?
RETURNING
  last_inventoried;

-- name: UpdateBook :execresult
UPDATE books
SET -- Note: you can not set a field to null via this query.
  title = COALESCE(sqlc.narg ('title'), title),
  authors = COALESCE(sqlc.narg ('authors'), authors),
  description = COALESCE(sqlc.narg ('description'), description),
  book_review = COALESCE(sqlc.narg ('book_review'), book_review)
WHERE
  id = sqlc.arg ('id');

-- name: FetchCopyByBarcode :one
SELECT
  *
FROM
  copies
WHERE
  barcode = ?;

-- name: FetchActiveHoldsForBook :many
SELECT
  *
FROM
  holds
WHERE
  book_id = ?
  AND expires_at < CURRENT_TIMESTAMP;

-- name: CreateCheckout :one
INSERT INTO
  checkouts (expires_at, copy_id, patron_id)
SELECT
  ?1,
  c.id,
  ?2
FROM
  copies c
WHERE
  c.id = ?3
  AND (
    (
      SELECT
        COUNT(*)
      FROM
        copies c2
      WHERE
        c2.book = c.book
    ) - (
      SELECT
        COUNT(*)
      FROM
        checkouts ch
        JOIN copies c3 ON c3.id = ch.copy_id
      WHERE
        c3.book = c.book
        AND ch.returned_at IS NULL
    )
  ) > (
    SELECT
      COUNT(*)
    FROM
      holds h
    WHERE
      h.book_id = c.book
      AND h.expires_at > CURRENT_TIMESTAMP
  )
RETURNING
  id;

-- name: CountCopiesForBook :one
SELECT
  COUNT(*)
FROM
  copies
WHERE
  book = ?;

-- name: ReturnCheckout :execresult
UPDATE checkouts
SET
  returned_at = CURRENT_TIMESTAMP
WHERE
  returned_at IS NULL
  AND id = ?;

-- name: ExtendDueDates :execresult
UPDATE checkouts
SET
  expires_at = ?
WHERE
  copy_id IN (sqlc.slice ('copy_ids'))
  AND returned_at IS NULL;

-- name: FetchActiveCheckoutsForBook :one
SELECT
  COUNT(*)
FROM
  checkouts ch
  JOIN copies cp ON cp.id = ch.copy_id
WHERE
  cp.book = ?
  AND ch.returned_at IS NULL;
