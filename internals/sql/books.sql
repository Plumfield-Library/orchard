-- name: CreateBook :one
INSERT INTO
  books (title, authors, description, book_review)
VALUES
  (?, ?, ?, ?)
RETURNING
  id;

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

-- name: UpdateBook :execresult
UPDATE books
SET -- Note: you can not set a field to null via this query.
  title = COALESCE(sqlc.narg ('title'), title),
  authors = COALESCE(sqlc.narg ('authors'), authors),
  description = COALESCE(sqlc.narg ('description'), description),
  book_review = COALESCE(sqlc.narg ('book_review'), book_review)
WHERE
  id = sqlc.arg ('id');

-- name: FetchBooksByCollection :many
SELECT
  *
FROM
  books
WHERE
  collection = ?
ORDER BY
  title ASC
LIMIT
  100
OFFSET
  ?;

-- name: FetchBooks :many
SELECT
  *
FROM
  books
ORDER BY
  title ASC
LIMIT
  100
OFFSET
  ?;

-- name: FetchBookById :one
SELECT
  *
FROM
  books
WHERE
  id = ?;
