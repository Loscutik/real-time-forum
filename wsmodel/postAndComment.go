package wsmodel

type Post struct {
	Theme        string `json:"theme"`
	Text         string `json:"text"`
	CategoriesID []int  `json:"categoriesID"`
}

func (p *Post) Validate() string {
	if validateField(p.Theme) {
		return "Post's theme missing"
	}
	if validateField(p.Text) {
		return "Post's text missing"
	}

	if len(p.CategoriesID) == 0 {
		return "Choose at least one category"
	}

	return ""
}

type PostPortions struct {
	AfterID      int    `json:"afterID"` // 0 or negative value to get posts from the last id
	PostsNumbers string `json:"numbers"` // if JS doesn't want to determine the PostsNumbers, it can return a non digital value. Server will convert the number to a int value and if it fails to convert it will use the default value from the const POSTS_ON_POSTSVIEW
}

type Comment struct {
	PostID int    `json:"post_id"`
	Text   string `json:"text"`
}

func (c *Comment) Validate() string {
	if validateField(c.Text) {
		return "Comment's text missing"
	}
	if c.PostID <= 0 {
		return "invalide post's ID"
	}
	return ""
}
