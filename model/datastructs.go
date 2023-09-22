package model

import (
	"errors"
	"fmt"
	"time"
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
	ID            int       `json:"id"`
	Name          string    `json:"name"`
	Password      []byte    `json:"-"`
	Email         string    `json:"email,omitempty"`
	DateCreate    time.Time `json:"dateCreate,omitempty"`
	DateBirth     time.Time `json:"dateBirth,omitempty"`
	Gender        string    `json:"gender,omitempty"`
	FirstName     string    `json:"firstName,omitempty"`
	LastName      string    `json:"lastName,omitempty"`
	Uuid          string    `json:"uuid,omitempty"`
	ExpirySession time.Time `json:"expirySession,omitempty"`
}

type message struct {
	Author       *User         `json:"author,omitempty"`
	Content      string        `json:"content"`
	DateCreate   time.Time     `json:"dateCreate,omitempty"`
	Likes        []int         `json:"likes,omitempty"` // index 0 keeps number of likes, index 1 keeps number of dislikes
	Images       []string      `json:"-"`
	UserReaction UserReactions `json:"userReaction,omitempty"` //-1 => no reaction
}

type Post struct {
	ID               int         `json:"id,omitempty"`
	Theme            string      `json:"theme"`
	Message          message     `json:"message"`
	Categories       []*Category `json:"categories"`
	Comments         []*Comment  `json:"comments,omitempty"`
	CommentsQuantity int         `json:"commentsQuantity,omitempty"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name,omitempty"`
}

type Comment struct {
	ID      int     `json:"id,omitempty"`
	PostID  int     `json:"postID"`
	Message message `json:"message"`
}

type Chat struct {
	ID      int           `json:"id"`
	Name    string        `json:"name"`
	Type    int           `json:"type"`
	//Members map[int]*User `json:"members"`
	Message []ChatMessage `json:"message"`
}

type ChatMessage struct {
	ID         int       `json:"id"`
	Author     *User     `json:"author,omitempty"`
	Content    string    `json:"content"`
	DateCreate time.Time `json:"dateCreate,omitempty"`
	Images     []string  `json:"-"`
}

type Filter struct {
	CategoryID       []int `json:"categoryID"`
	AuthorID         int   `json:"authorID"`
	LikedByUserID    int   `json:"likedByUserID"`
	DisLikedByUserID int   `json:"disLikedByUserID"`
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
	return fmt.Sprintf(`user: name: %s (id: %d)`, u.Name, u.ID)
}

func (u *User) StringFull() string {
	if u == nil {
		return "nil"
	}
	return fmt.Sprintf(`user: {
		    id:           %d
		    name:         %s
		    email:        %s
		    password:     %s
		    DataCreate:   %s
		    session: uuid %s
			till:         %v
		    DateBirth:    %s
		    Gender:       %s
		    First Name:   %s
		    Last Name:    %s
			}`,
		u.ID, u.Name, u.Email, "****", u.DateCreate.String(), u.Uuid, u.ExpirySession, u.DateBirth, u.Gender, u.FirstName, u.LastName)
}

func (p *Post) String() string {
	if p == nil {
		return "nil"
	}
	return fmt.Sprintf("id: %d | Theme: %s\nMessage: \n%s\nCategories: \n%v\nComments: \n%v\n",
		p.ID, p.Theme, p.Message.String(), p.Categories, p.Comments)
}

func (m *message) String() string {
	if m == nil {
		return "nil"
	}
	return fmt.Sprintf("   Author: (%p)\n   %v\n   Content: %s\n   DataCreate: %s | Likes: %#v | UserReaction: %#v\n",
		m.Author, m.Author, m.Content, m.DateCreate.String(), m.Likes, m.UserReaction)
}

func (c *Category) String() string {
	if c == nil {
		return "nil"
	}
	return fmt.Sprintf("categ id: %d | name: %s\n", c.ID, c.Name)
}

func (c *Chat) String() string {
	if c == nil {
		return "nil"
	}
	// members := ""
	// for _, m := range c.Members {
	// 	members += fmt.Sprintf("- %s(id%d) -", m.Name, m.ID)
	// }
	messages := ""
	for _, m := range c.Message {
		messages += fmt.Sprintf("%s\n--------\n", m)
	}
	return fmt.Sprintf("chat id: %d | name: %s | type: %d  \n   Messages:\n%s\n\n", c.ID, c.Name, c.Type, messages)
}

func (m ChatMessage) String() string {
	return fmt.Sprintf("    Author:    %s\n    Content: %s\n    DataCreate: %s \n",
		m.Author.Name, m.Content, m.DateCreate.String())
}

func (c *Comment) String() string {
	if c == nil {
		return "nil"
	}
	return fmt.Sprintf("comment id: %d | Comment Message: \n%s\n", c.ID, c.Message.String())
}

/*
checkID must return true if a user with the given ID has to be added to the result of selection from DB
*/
type IdChecker interface {
	CheckID(id int) bool
}
