package mattnsqlite3

import (
	"database/sql"
	"fmt"
	"strings"

	"sqlitebench/integrations"

	_ "github.com/mattn/go-sqlite3"
)

type integration struct {
	db *sql.DB
}

func Open(name string, storage integrations.Storage) (integrations.Integration, error) {
	db, err := sql.Open("sqlite3", name)
	if err != nil {
		return nil, fmt.Errorf("open sqlite3: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	return &integration{db: db}, nil
}

func (g *integration) CreateSchema() error {
	_, err := g.db.Exec(integrations.SchemaSQL())
	return err
}

func (g *integration) InsertUsers(users []integrations.User) error {
	tx, err := g.db.Begin()
	if err != nil {
		return err
	}

	const batchSize = 200
	for start := 0; start < len(users); start += batchSize {
		end := min(start+batchSize, len(users))
		batch := users[start:end]

		var sqlBuilder strings.Builder
		sqlBuilder.WriteString(`INSERT INTO users (id, name, score, active, note) VALUES `)

		args := make([]any, 0, len(batch)*5)
		for i, user := range batch {
			if i > 0 {
				sqlBuilder.WriteString(", ")
			}
			sqlBuilder.WriteString("(?, ?, ?, ?, ?)")
			args = append(args,
				user.ID, user.Name, user.Score, user.Active, integrations.NoteArg(user),
			)
		}

		if _, err := tx.Exec(sqlBuilder.String(), args...); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (g *integration) DeleteAllUsers() error {
	_, err := g.db.Exec(`DELETE FROM users`)
	return err
}

func (g *integration) UserByID(id int) (integrations.User, error) {
	var (
		user   integrations.User
		name   string
		score  int
		active int
		note   sql.NullString
	)
	err := g.db.QueryRow(
		`SELECT id, name, score, active, note FROM users WHERE id = ?`,
		id,
	).Scan(&user.ID, &name, &score, &active, &note)
	if err != nil {
		return user, err
	}
	return scanUser(user.ID, active, name, score, note), nil
}

func (g *integration) UsersWithMinScore(minScore int) ([]integrations.User, error) {
	rows, err := g.db.Query(
		`SELECT id, name, score, active, note FROM users WHERE score >= ? ORDER BY id`,
		minScore,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	var users []integrations.User
	for rows.Next() {
		var (
			id     int
			name   string
			score  int
			active int
			note   sql.NullString
		)
		if err := rows.Scan(&id, &name, &score, &active, &note); err != nil {
			return nil, err
		}
		users = append(users, scanUser(id, active, name, score, note))
	}
	return users, rows.Err()
}

func (g *integration) UpdateNote(id int, note string) error {
	_, err := g.db.Exec(`UPDATE users SET note = ? WHERE id = ?`, note, id)
	return err
}

func (g *integration) DeleteInactive() error {
	_, err := g.db.Exec(`DELETE FROM users WHERE active = 0`)
	return err
}

func (g *integration) CountUsers() (int, error) {
	var count int
	err := g.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count)
	return count, err
}

func (g *integration) Close() error {
	return g.db.Close()
}

func scanUser(
	id, active int, name string, score int, note sql.NullString,
) integrations.User {
	return integrations.User{
		ID:      id,
		Name:    name,
		Score:   score,
		Active:  active == 1,
		HasNote: note.Valid,
		Note:    note.String,
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
