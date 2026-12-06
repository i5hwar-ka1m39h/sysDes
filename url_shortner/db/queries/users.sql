-- name: CreateUser :one
INSERT INTO users(name, email, password) VALUES ($1,$2,$3) RETURNING *;




-- name: GetAllUsers :many
SELECT * FROM users;


-- name: GetUser :one
SELECT * FROM users WHERE id= $1;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: UpdatePassword :exec
UPDATE users SET password= $2 where id=$1;
