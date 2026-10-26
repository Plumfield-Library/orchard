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
