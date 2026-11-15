-- name: FetchAllCollections :many
SELECT
  *
FROM
  collections
ORDER BY
  name DESC;
