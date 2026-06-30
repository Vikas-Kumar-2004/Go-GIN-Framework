-- name: CreateProduct :one
INSERT INTO products (name, price, available)
VALUES ($1, $2, $3)
RETURNING id, name, price, available, created;


-- name: GetProduct :one
SELECT id, name, price, available, created
FROM products
WHERE id = $1;


-- name: ListProducts :many
SELECT id, name, price, available, created
FROM products
ORDER BY id;


-- name: UpdateProduct :one
UPDATE products
SET name = $2,
    price = $3,
    available = $4
WHERE id = $1
RETURNING id, name, price, available, created;


-- name: DeleteProduct :exec
DELETE FROM products
WHERE id = $1;