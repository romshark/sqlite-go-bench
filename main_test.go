package sqlitebench_test

import (
	"fmt"
	"testing"

	"sqlitebench/integrations"
	"sqlitebench/integrations/mattnsqlite3"
	"sqlitebench/integrations/sqinngo"

	"github.com/stretchr/testify/require"
)

func TestIntegrations(t *testing.T) {
	for _, spec := range integrationSpecs() {
		t.Run(spec.Name, func(t *testing.T) {
			for _, storage := range storageModes() {
				t.Run(storage.String(), func(t *testing.T) {
					if reason := spec.Reason(); reason != "" {
						t.Skip(reason)
					}

					db, err := spec.Open(integrations.DBName(t, storage), storage)
					require.NoError(t, err)
					t.Cleanup(func() {
						require.NoError(t, db.Close(), "close %s/%s", spec.Name, storage)
					})

					require.NoError(t, db.CreateSchema())
					require.NoError(t, db.InsertUsers(sampleUsers()))

					count, err := db.CountUsers()
					require.NoError(t, err)
					require.Equal(t, 3, count)

					gotUser, err := db.UserByID(2)
					require.NoError(t, err)
					wantUser := sampleUsers()[1]
					require.Equal(t, wantUser, gotUser)

					gotRange, err := db.UsersWithMinScore(20)
					require.NoError(t, err)
					wantRange := []integrations.User{sampleUsers()[1], sampleUsers()[2]}
					require.Equal(t, wantRange, gotRange)

					require.NoError(t, db.UpdateNote(2, "promoted"))
					gotUser, err = db.UserByID(2)
					require.NoError(t, err)
					require.True(t, gotUser.HasNote)
					require.Equal(t, "promoted", gotUser.Note)

					require.NoError(t, db.DeleteInactive())
					count, err = db.CountUsers()
					require.NoError(t, err)
					require.Equal(t, 2, count)
				})
			}
		})
	}
}

func BenchmarkIntegrations(b *testing.B) {
	for _, spec := range integrationSpecs() {
		for _, storage := range storageModes() {
			b.Run(spec.Name+"/"+storage.String()+"/insert_1000", func(b *testing.B) {
				if reason := spec.Reason(); reason != "" {
					b.Skip(reason)
				}

				users := makeUsers(1000)
				db, err := spec.Open(integrations.DBName(b, storage), storage)
				require.NoError(b, err)
				b.Cleanup(func() {
					if err := db.Close(); err != nil {
						b.Errorf("close: %v", err)
					}
				})
				require.NoError(b, db.CreateSchema())

				b.ReportAllocs()
				for b.Loop() {
					b.StopTimer()
					if err := db.DeleteAllUsers(); err != nil {
						b.Fatalf("delete all users: %v", err)
					}
					b.StartTimer()
					if err := db.InsertUsers(users); err != nil {
						b.Fatalf("insert users: %v", err)
					}
				}
			})

			b.Run(spec.Name+"/"+storage.String()+"/point_lookup", func(b *testing.B) {
				if reason := spec.Reason(); reason != "" {
					b.Skip(reason)
				}

				users := makeUsers(10_000)
				db, err := spec.Open(integrations.DBName(b, storage), storage)
				require.NoError(b, err)
				b.Cleanup(func() {
					if err := db.Close(); err != nil {
						b.Errorf("close: %v", err)
					}
				})
				require.NoError(b, db.CreateSchema())
				require.NoError(b, db.InsertUsers(users))

				i := 0
				for b.Loop() {
					user, err := db.UserByID(users[i%len(users)].ID)
					if err != nil {
						b.Fatalf("user by id: %v", err)
					}
					sinkUser = user
					i++
				}
			})

			b.Run(spec.Name+"/"+storage.String()+"/range_query", func(b *testing.B) {
				if reason := spec.Reason(); reason != "" {
					b.Skip(reason)
				}

				users := makeUsers(10_000)
				db, err := spec.Open(integrations.DBName(b, storage), storage)
				require.NoError(b, err)
				b.Cleanup(func() {
					if err := db.Close(); err != nil {
						b.Errorf("close: %v", err)
					}
				})
				require.NoError(b, db.CreateSchema())
				require.NoError(b, db.InsertUsers(users))

				for b.Loop() {
					rows, err := db.UsersWithMinScore(9_500)
					if err != nil {
						b.Fatalf("range query: %v", err)
					}
					sinkUsers = rows
				}
			})
		}
	}
}

var (
	sinkUser  integrations.User
	sinkUsers []integrations.User
)

func integrationSpecs() []integrations.Spec {
	return []integrations.Spec{
		{
			Name:   "mattn/go-sqlite3",
			Open:   mattnsqlite3.Open,
			Reason: func() string { return "" },
		},
		{
			Name:   "cvilsmeier/sqinn-go",
			Open:   sqinngo.Open,
			Reason: sqinngo.UnavailableReason,
		},
	}
}

func storageModes() []integrations.Storage {
	return []integrations.Storage{
		integrations.StorageMemory,
		integrations.StorageDisk,
	}
}

func sampleUsers() []integrations.User {
	return []integrations.User{
		{ID: 1, Name: "Ada", Score: 10, Active: true, HasNote: true, Note: "founder"},
		{ID: 2, Name: "Bjarne", Score: 20, Active: false},
		{ID: 3, Name: "Carol", Score: 30, Active: true, HasNote: true, Note: "vip"},
	}
}

func makeUsers(n int) []integrations.User {
	users := make([]integrations.User, n)
	for i := range users {
		users[i] = integrations.User{
			ID:      i + 1,
			Name:    fmt.Sprintf("user-%06d", i+1),
			Score:   i + 1,
			Active:  i%2 == 0,
			HasNote: i%5 == 0,
			Note:    fmt.Sprintf("note-%06d", i+1),
		}
	}
	return users
}
