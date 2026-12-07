-- name: NextNumber :one
-- NextNumber takes the next Number of the one sequence all Fios share. The
-- counter row stays locked until the transaction ends, and a rollback
-- returns the Number.
INSERT INTO fio_number (last) VALUES (1)
ON CONFLICT (singleton) DO UPDATE SET last = fio_number.last + 1
RETURNING last;

-- name: CreateFio :exec
-- CreateFio inserts a Fio. Status is never written: the database derives it
-- from Phase.
INSERT INTO fio (id, number, title, body, priority, phase, author_id)
VALUES ($1, $2, $3, $4, $5, $6, $7);
