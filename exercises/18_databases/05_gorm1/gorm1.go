// gorm1: GORM: objects instead of rows
//
// GORM is Go's most popular ORM: you work with structs and it writes the SQL.
// Convenient, but keep an eye on the queries it sends.
//
// YOUR TASK: complete the models and the functions. A User has many Posts.
//
// Check it:  go run . check gorm1
// Stuck?     go run . hint gorm1

package gorm1

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name string `gorm:"uniqueIndex"`
	// TODO: the posts
}

type Post struct {
	gorm.Model
	Title     string
	Published bool
	// TODO: the user this post belongs to
}

// AddUser stores a user along with posts of the given titles.
func AddUser(db *gorm.DB, name string, titles ...string) error {
	// TODO
	return nil
}

// Publish marks a post as published. A title that doesn't exist gives
// gorm.ErrRecordNotFound.
func Publish(db *gorm.DB, title string) error {
	// TODO
	return nil
}

// Overview returns the number of published posts per user name, for all users.
// It must not send more than 2 queries, however many users there are.
func Overview(db *gorm.DB) (map[string]int, error) {
	// TODO
	return nil, nil
}
