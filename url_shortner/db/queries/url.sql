-- name: CreateUrl :one
INSERT INTO url_data(
original_url,
short,
owner
) VALUES($1,$2,$3) RETURNING *;



-- name: GetAllUrls :many
SELECT * FROM url_data;

-- name: GetUrl :one
SELECT * FROM url_data where short = $1;

-- name: GetVisitCount :one
SELECT visits FROM url_data WHERE original_url = $1;


-- name: GetAllShortsOfUser :many
SELECT * FROM url_data WHERE owner = $1;


-- name: ExpireUrl :exec
DELETE FROM url_data WHERE CURRENT_TIMESTAMP + (expireIn * INTERVAL '1 day') >= createdAt;


-- name: DeleteUrl :exec
DELETE FROM url_data WHERE original_url = $1;




