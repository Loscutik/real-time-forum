package wsmodel
//TODO ?if it will not take too much work, add Data field to Post and Comment structs to get it from frontend
//TODO ?if it will not take too much work, rename fields Text to Content or fields Content in model package to Text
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

// TODO rename to RequestPortions, MessageNumbers cause it used for chat message also
type MessagePortions struct {
	AfterID      int    `json:"afterID"` // 0 or negative value to get posts from the last id
	PostsNumbers string `json:"numbers"` // if JS doesn't want to determine the PostsNumbers, it can return a non digital value. Server will convert the number to a int value and if it fails to convert it will use the default value from the const POSTS_ON_POSTSVIEW
}
