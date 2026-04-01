package integrations

import (
	"path/filepath"
	"testing"
)

type User struct {
	ID      int
	Name    string
	Score   int
	Active  bool
	HasNote bool
	Note    string
}

type Integration interface {
	CreateSchema() error
	InsertUsers([]User) error
	DeleteAllUsers() error
	UserByID(int) (User, error)
	UsersWithMinScore(int) ([]User, error)
	UpdateNote(int, string) error
	DeleteInactive() error
	CountUsers() (int, error)
	Close() error
}

type Storage string

const (
	StorageMemory Storage = "memory"
	StorageDisk   Storage = "disk"
)

func (s Storage) String() string {
	return string(s)
}

type Spec struct {
	Name   string
	Open   func(name string, storage Storage) (Integration, error)
	Reason func() string
}

func DBName(tb testing.TB, storage Storage) string {
	tb.Helper()

	switch storage {
	case StorageMemory:
		return ":memory:"
	case StorageDisk:
		return filepath.Join(tb.TempDir(), "sqlitebench.db")
	default:
		tb.Fatalf("unknown storage mode %q", storage)
		return ""
	}
}

func SchemaSQL() string {
	return `
CREATE TABLE users (
	id INTEGER PRIMARY KEY,
	name TEXT NOT NULL,
	score INTEGER NOT NULL,
	active INTEGER NOT NULL,
	note TEXT
)`
}

func NoteArg(user User) any {
	if !user.HasNote {
		return nil
	}
	return user.Note
}
