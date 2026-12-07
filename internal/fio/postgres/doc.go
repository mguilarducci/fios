// Package postgres stores Fios in Postgres. Its data access code is generated
// by sqlc, from the migrations and the queries in the queries directory, into
// an internal package, so only this adapter runs them.
package postgres

// sqlc resolves the paths in sqlc.yaml relative to that file.
//go:generate go tool sqlc generate -f ../../../sqlc.yaml
