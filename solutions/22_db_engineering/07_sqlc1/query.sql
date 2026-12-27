-- name: GetAccount :one
SELECT id, owner, balance FROM accounts WHERE id = $1;

-- name: AddBalance :execrows
UPDATE accounts SET balance = balance + sqlc.arg(amount)
WHERE id = sqlc.arg(id) AND balance + sqlc.arg(amount) >= 0;

-- name: AddJournal :exec
INSERT INTO journal (from_id, to_id, amount) VALUES ($1, $2, $3);
