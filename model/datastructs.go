package model

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

const (
	ADM_NAME  = "admin"
	ADM_EMAIL = "admin@forum.com"
	ADM_PASS  = "admin"
)

type Time time.Time

// Tables' names for likes
const (
	POSTS_LIKES    = "posts_likes"
	COMMENTS_LIKES = "comments_likes"
)
const N_LIKES = 2

const (
	LIKE UserReactions = iota
	DISLIKE
)

var (
	ErrNoRecord        = errors.New("there is no record in the DB")
	ErrTooManyRecords  = errors.New("there are more than one record")
	ErrUnique          = errors.New("unique constraint failed")
	ErrUniqueUserName  = errors.New("user with the given name already exists")
	ErrUniqueUserEmail = errors.New("user with the given email already exists")
)

type UserReactions int

type User struct {
	ID            int
	Name          string
	Password      []byte
	Email         string
	DateCreate    time.Time
	Uuid          string
	ExpirySession sql.NullTime
}

type message struct {
	Author     *User
	Content    string
	DateCreate time.Time
	Likes      []int // index 0 keeps number of likes, index 1 keeps number of dislikes
	Images     []string
	UserReaction UserReactions
}

type Post struct {
	ID               int
	Theme            string
	Message          message
	Categories       []*Category
	Comments         []*Comment
	CommentsQuantity int
}

type Category struct {
	ID   int
	Name string
}

type Comment struct {
	ID      int
	PostID  int
	Message message
}

type Filter struct {
	CategoryID                                []int
	AuthorID, LikedByUserID, DisLikedByUserID int
}

func (f *Filter) IsCheckedCategory(id int) bool {
	for _, c := range f.CategoryID {
		if id == c {
			return true
		}
	}
	return false
}

func (u *User) String() string {
	if u == nil {
		return "nil"
	}
	return fmt.Sprintf("user id: %d --  name: %s --  email: %s --  password: %s --  DataCreate: %s --  session: %s\n",
		u.ID, u.Name, u.Email, u.Password, u.DateCreate.String(), u.Uuid)
}

func (p *Post) String() string {
	if p == nil {
		return "nil"
	}
	return fmt.Sprintf("id: %d -- Theme: %s\nMessage: \n%s\nCategories: \n%v\nComments: \n%v\n",
		p.ID, p.Theme, p.Message.String(), p.Categories, p.Comments)
}

func (m *message) String() string {
	if m == nil {
		return "nil"
	}
	return fmt.Sprintf("  Author: (%p)\n  %v\n  Content: %s\n  DataCreate: %s -- Likes: %#v\n",
		m.Author, m.Author, m.Content, m.DateCreate.String(), m.Likes)
}

func (c *Category) String() string {
	if c == nil {
		return "nil"
	}
	return fmt.Sprintf("categ id: %d -- name: %s\n", c.ID, c.Name)
}

func (c *Comment) String() string {
	if c == nil {
		return "nil"
	}
	return fmt.Sprintf("comment id: %d -- Comment Message: \n%s\n", c.ID, c.Message.String())
}
