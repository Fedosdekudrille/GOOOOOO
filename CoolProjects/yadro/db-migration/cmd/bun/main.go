package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq" // PostgreSQL driver
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/extra/bundebug"
)

func main() {
	sqldb, err := sql.Open("postgres", "user=postgres password=3772 dbname=migration sslmode=disable")
	if err != nil {
		log.Fatalf("Error opening database: %v", err)
	}
	db := bun.NewDB(sqldb, pgdialect.New())

	db.AddQueryHook(bundebug.NewQueryHook(bundebug.WithVerbose(true)))

	defer db.Close()

	ctx := context.Background()

	if err := db.ResetModel(ctx, (*User)(nil)); err != nil {
		log.Fatalf("Error creating table: %v", err)
	}

	// Create a new user
	user := &User{
		Username: "johndoe",
		Email:    "john@example.com",
		Age:      30,
	}

	_, err = db.NewInsert().Model(user).Exec(ctx)
	if err != nil {
		log.Fatalf("Error inserting user: %v", err)
	}

	// Read the user
	var users []User
	err = db.NewSelect().Model(&users).Scan(ctx)
	if err != nil {
		log.Fatalf("Error reading users: %v", err)
	}

	fmt.Printf("Users: %+v\n", users)

	// Update the user
	user.Age = 31
	_, err = db.NewUpdate().Model(user).WherePK().Exec(ctx)
	if err != nil {
		log.Fatalf("Error updating user: %v", err)
	}

	// Delete the user
	_, err = db.NewDelete().Model(user).WherePK().Exec(ctx)
	if err != nil {
		log.Fatalf("Error deleting user: %v", err)
	}
}
