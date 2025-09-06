package main

import (
	"github.com/uptrace/bun"
)

type User struct {
	bun.BaseModel `bun:"table:users"`

	ID       int    `bun:",pk,autoincrement"`
	Username string `bun:"username,notnull"`
	Email    string `bun:"email,notnull,unique"`
	Age      int    `bun:"age,notnull"`
}
