// gorm1: GORM: objects instead of rows (one possible solution)

package gorm1

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name  string `gorm:"uniqueIndex"`
	Posts []Post
}

type Post struct {
	gorm.Model
	Title     string
	Published bool
	UserID    uint
}

// AddUser stores a user along with posts of the given titles.
func AddUser(db *gorm.DB, name string, titles ...string) error {
	u := User{Name: name}
	for _, t := range titles {
		u.Posts = append(u.Posts, Post{Title: t})
	}
	return db.Create(&u).Error
}

// Publish marks a post as published. A title that doesn't exist gives
// gorm.ErrRecordNotFound.
func Publish(db *gorm.DB, title string) error {
	res := db.Model(&Post{}).Where("title = ?", title).Update("published", true)
	if res.Error == nil && res.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return res.Error
}

// Overview returns the number of published posts per user name, for all users.
// It must not send more than 2 queries, however many users there are.
func Overview(db *gorm.DB) (map[string]int, error) {
	var users []User
	if err := db.Preload("Posts", "published = ?", true).Find(&users).Error; err != nil {
		return nil, err
	}
	out := map[string]int{}
	for _, u := range users {
		out[u.Name] = len(u.Posts)
	}
	return out, nil
}
