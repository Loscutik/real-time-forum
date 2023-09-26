package wsmodel

// TODO ?if it will not take too much work, add Data field to Post and Comment structs to get it from frontend
// TODO ?if it will not take too much work, rename fields Text to Content or fields Content in model package to Text
import (
	"time"

	"forum/model"
)

type Post struct {
	Theme        string `json:"theme"`
	Text         string `json:"text"`
	CategoriesID []int  `json:"categoriesID"`
}

func (p *Post) Validate() string {
	if isEmpty(p.Theme) {
		return "Post's theme missing"
	}
	if isEmpty(p.Text) {
		return "Post's text missing"
	}

	if len(p.CategoriesID) == 0 {
		return "Choose at least one category"
	}

	return ""
}

type Comment struct {
	PostID int    `json:"post_id"`
	Text   string `json:"text"`
}

func (c *Comment) Validate() string {
	if isEmpty(c.Text) {
		return "Comment's text missing"
	}
	if c.PostID <= 0 {
		return "invalide post's ID"
	}
	return ""
}

type ChatMessage struct {
	Text   string      `json:"messageText"`
	Author *model.User `json:"author,omitempty"`
	Date   time.Time   `json:"date"`
}

func (m *ChatMessage) Validate() string {
	if m.Date.Before(time.Date(2003, time.September, 1, 0, 0, 0, 0, time.UTC)) {
		return "Date is too old"
	}
	if isEmpty(m.Text) {
		return "text is missing"
	}

	return ""
}

type PrivatChat struct {
	ID            int           `json:"id"`
	Name          string        `json:"name"`
	CurrentUser   *model.User   `json:"currentUser"`
	RecipientUser *model.User   `json:"recipientUser"`
	Messages       []model.ChatMessage `json:"message"`
}
