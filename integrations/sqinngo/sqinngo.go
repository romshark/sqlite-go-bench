package sqinngo

import (
	"database/sql"
	"errors"
	"fmt"
	"os"

	"sqlitebench/integrations"

	sqinn "github.com/cvilsmeier/sqinn-go/v2"
	"github.com/cvilsmeier/sqinn-go/v2/prebuilt"
)

type integration struct {
	sq *sqinn.Sqinn
}

func Open(name string, storage integrations.Storage) (integrations.Integration, error) {
	sq, err := sqinn.Launch(sqinn.Options{
		Sqinn: sqinnPath(),
		Db:    name,
	})
	if err != nil {
		return nil, fmt.Errorf("launch sqinn: %w", err)
	}
	return &integration{sq: sq}, nil
}

func UnavailableReason() string {
	if path := os.Getenv("SQINN_PATH"); path != "" {
		return ""
	}
	dirname, _, err := prebuilt.Extract()
	if err == nil {
		_ = os.RemoveAll(dirname)
		return ""
	}
	return fmt.Sprintf("sqinn-go benchmark requires a supported embedded prebuilt or "+
		"SQINN_PATH override: %v", err)
}

func (s *integration) CreateSchema() error {
	return s.sq.ExecSql(integrations.SchemaSQL())
}

func (s *integration) InsertUsers(users []integrations.User) error {
	if err := s.sq.ExecSql("BEGIN"); err != nil {
		return err
	}

	values := make([]any, 0, len(users)*5)
	for _, user := range users {
		values = append(values,
			user.ID, user.Name, user.Score,
			boolToInt(user.Active), integrations.NoteArg(user),
		)
	}

	err := s.sq.ExecParams(
		`INSERT INTO users (id, name, score, active, note) VALUES (?, ?, ?, ?, ?)`,
		len(users),
		5,
		sqinn.Bind(values),
	)
	if err != nil {
		_ = s.sq.ExecSql("ROLLBACK")
		return err
	}
	return s.sq.ExecSql("COMMIT")
}

func (s *integration) DeleteAllUsers() error {
	return s.sq.ExecSql(`DELETE FROM users`)
}

func (s *integration) UserByID(id int) (integrations.User, error) {
	rows, err := s.sq.QueryRows(
		`SELECT id, name, score, active, note FROM users WHERE id = ?`,
		sqinn.Bind([]any{id}),
		[]byte{
			sqinn.ValInt32, sqinn.ValString,
			sqinn.ValInt32, sqinn.ValInt32, sqinn.ValString,
		},
	)
	if err != nil {
		return integrations.User{}, err
	}
	if len(rows) == 0 {
		return integrations.User{}, sql.ErrNoRows
	}
	return rowToUser(rows[0]), nil
}

func (s *integration) UsersWithMinScore(minScore int) ([]integrations.User, error) {
	rows, err := s.sq.QueryRows(
		`SELECT id, name, score, active, note FROM users WHERE score >= ? ORDER BY id`,
		sqinn.Bind([]any{minScore}),
		[]byte{
			sqinn.ValInt32, sqinn.ValString,
			sqinn.ValInt32, sqinn.ValInt32, sqinn.ValString,
		},
	)
	if err != nil {
		return nil, err
	}
	users := make([]integrations.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, rowToUser(row))
	}
	return users, nil
}

func (s *integration) UpdateNote(id int, note string) error {
	return s.sq.ExecParams(
		`UPDATE users SET note = ? WHERE id = ?`,
		1,
		2,
		sqinn.Bind([]any{note, id}),
	)
}

func (s *integration) DeleteInactive() error {
	return s.sq.ExecSql(`DELETE FROM users WHERE active = 0`)
}

func (s *integration) CountUsers() (int, error) {
	rows, err := s.sq.QueryRows(`SELECT COUNT(*) FROM users`,
		nil, []byte{sqinn.ValInt32})
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, errors.New("count query returned no rows")
	}
	return rows[0][0].Int32, nil
}

func (s *integration) Close() error {
	return s.sq.Close()
}

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func rowToUser(row []sqinn.Value) integrations.User {
	user := integrations.User{
		ID:     row[0].Int32,
		Name:   row[1].String,
		Score:  row[2].Int32,
		Active: row[3].Int32 == 1,
	}
	if row[4].Type != sqinn.ValNull {
		user.HasNote = true
		user.Note = row[4].String
	}
	return user
}

func sqinnPath() string {
	if path := os.Getenv("SQINN_PATH"); path != "" {
		return path
	}
	return ""
}
