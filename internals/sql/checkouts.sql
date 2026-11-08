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
