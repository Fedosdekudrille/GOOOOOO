package main

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

type User struct {
	ID       int
	Username string
	Email    string
}

func (u *User) String() string {
	return u.Username
}

func main() {
	db, err := sql.Open("postgres", "user=postgres password=3772 dbname=migration sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	// Example: Select a user
	var user User
	err = db.QueryRow("SELECT id, username, email FROM users WHERE id = $1", 1).Scan(&user.ID, &user.Username, &user.Email)
	if err != nil {
		log.Fatal(err)
	}
	log.Println(user)

	// Example: Insert a new user
	_, err = db.Exec("INSERT INTO users (username, email) VALUES ($1, $2)", "testuser", "testuser@example.com")
	if err != nil {
		log.Fatal(err)
	}

	log.Println("User inserted successfully")
}
