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
  b.*,
  CAST(
    COALESCE(
      json_group_array(json_object('id', t.id, 'name', t.name)) FILTER (
        WHERE
          t.id IS NOT NULL
      ),
      '[]'
    ) AS TEXT
  ) AS tags
FROM
  books b
  LEFT JOIN tags_books tb ON b.id = tb.book
  LEFT JOIN tags t ON t.id = tb.tag
WHERE
  b.id = ?
GROUP BY
  b.id;
