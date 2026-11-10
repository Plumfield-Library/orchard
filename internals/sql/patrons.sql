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

-- name: FetchPatron :one
SELECT
  *
FROM
  patrons
WHERE
  id = ?;
