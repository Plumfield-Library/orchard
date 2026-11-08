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

-- name: FetchActiveHoldsForBook :many
SELECT
  *
FROM
  holds
WHERE
  book_id = ?
  AND expires_at < CURRENT_TIMESTAMP;
