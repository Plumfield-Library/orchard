-- name: CreateCopy :one
INSERT INTO
  copies (collection, format, book)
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
  collection = ?
WHERE
  id = ?
RETURNING
  id;

-- name: InventoryCopy :one
UPDATE copies
SET
  last_inventoried = CURRENT_TIMESTAMP,
  status = ?
WHERE
  id = ?
RETURNING
  last_inventoried;

-- name: FetchCopyByBarcode :one
SELECT
  *
FROM
  copies
WHERE
  barcode = ?;

-- name: CountCopiesForBook :one
SELECT
  COUNT(*)
FROM
  copies
WHERE
  book = ?;
