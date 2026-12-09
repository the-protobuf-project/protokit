// Package types holds protokit's generic, backend-neutral type utilities:
// classifying a proto field to a neutral schema.FieldType (ClassifyField),
// deciding whether a message relationalizes into its own table
// (Relationalizable), and the datasource Provider a generator groups by. Backend
// type projections (SQL, Solidity) live in each generator, not here.
package types

import "fmt"

// Provider identifies the datasource backend a generator groups by. protokit
// stores it as a plain string on schema.Database and uses it only for grouping
// and conflict detection; each generator interprets the value itself, and
// refuses a provider it cannot render.
type Provider string

const (
	Postgres Provider = "postgres"
	MongoDB  Provider = "mongodb"
	// EVM marks a datasource whose backend is an EVM chain (Solidity contracts +
	// an off-chain indexer) rather than a SQL database. The IR still infers
	// canonical PostgreSQL types from the proto; the solidity and subgraph targets
	// project those onto chain-native types. Selecting EVM gates a datasource to
	// the chain targets and away from the relational ones.
	EVM Provider = "evm"

	// The record backends of the runtimes (runtime-rs's tpp-database,
	// runtime-go's database), beyond Postgres and MongoDB. The IR still infers
	// canonical PostgreSQL types for them; a generator that cannot render one
	// refuses it.

	// MySQL is a MySQL (or MariaDB) database.
	MySQL Provider = "mysql"
	// SQLite is a SQLite database file.
	SQLite Provider = "sqlite"
	// D1 is Cloudflare D1, SQLite served over HTTP.
	D1 Provider = "d1"
	// Redis keeps each record under a key in Redis.
	Redis Provider = "redis"
	// TauriStore keeps records in a Tauri app's store file
	// (tauri-plugin-store), for desktop and mobile apps.
	TauriStore Provider = "tauri_store"
)

// ParseProvider normalizes a datasource provider string. Empty means Postgres.
func ParseProvider(s string) (Provider, error) {
	switch s {
	case "", "postgres", "postgresql":
		return Postgres, nil
	case "mongodb", "mongo":
		return MongoDB, nil
	case "evm", "ethereum":
		return EVM, nil
	case "mysql", "mariadb":
		return MySQL, nil
	case "sqlite", "sqlite3":
		return SQLite, nil
	case "d1":
		return D1, nil
	case "redis":
		return Redis, nil
	case "tauri_store", "tauri-store":
		return TauriStore, nil
	default:
		return "", fmt.Errorf("unknown datasource provider %q (want postgres, mysql, sqlite, d1, mongodb, redis, tauri_store, or evm)", s)
	}
}

// Relational reports whether p is a SQL database, whose tables can carry
// constraints across one another.
func (p Provider) Relational() bool {
	switch p {
	case Postgres, MySQL, SQLite, D1:
		return true
	}
	return false
}
