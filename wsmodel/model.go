package wsmodel

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"forum/model"

	"golang.org/x/crypto/bcrypt"
)

const (
	CurrentSession             = "currentSession"
	ERROR                      = "ERROR"
	RegisterRequest            = "registerRequest"
	RegisterReply              = "registerReply"
	LoginRequest               = "loginRequest"
	LoginReply                 = "loginReply"
	LogoutRequest              = "logoutRequest"
	LogoutReply                = "logoutReply"
	PostsPortionRequest        = "PostsPortionRequest"
	PostsPortionReply          = "PostsPortionReply"
	FullPostAndCommentsRequest = "fullPostAndCommentsRequest"
	FullPostAndCommentsReply   = "fullPostAndCommentsReply"
	NewPostRequest             = "newPostRequest"
	NewPostReply               = "newPostReply"
	NewCommentRequest          = "newCommentRequest"
	NewCommentReply            = "newCommentReply"
	OnlineUsersRequest         = "onlineUsersRequest"
	OnlineUsersReply           = "onlineUsersReply"

	/*
		10) chatHistoryRequest (Client to server, to see past sent messages)
		11) chatHistoryReply (Server to client)
		12) outgoingMessage (Client to server)
		13) incomingMessage (Server to client)
	*/
)

var ErrWarning = errors.New("Warning")

type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

func (m *Message) String() string {
	if m == nil {
		return "nil"
	}
	return fmt.Sprintf("Type: %s | Payload: %s\n", m.Type, m.Payload)
}

func (m *Message) IsAuthentification() bool {
	return strings.HasPrefix(m.Type, "login") || strings.HasPrefix(m.Type, "logout") || strings.HasPrefix(m.Type, "register")
}

func (m *Message) CreateMessageReply(result string, data any) (Message, error) {
	messageType, ok := strings.CutSuffix(m.Type, "Request")
	if !ok {
		return Message{}, fmt.Errorf("bad request message type: %s", m.Type)
	}
	messageType += "Reply"

	return CreateMessage(messageType, result, data)
}

func CreateMessage(messageType string, result string, data any) (Message, error) {
	payload, err := json.Marshal(Payload{Result: result, Data: data})
	if err != nil {
		return Message{}, err
	}
	fmt.Printf("message to send: type: %s  |  payload:  %s\n", messageType, payload)
	message := Message{
		Type:    messageType,
		Payload: payload,
	}
	return message, nil
}

type Payload struct {
	Result string `json:"result"`
	Data   any    `json:"data,omitempty"` // TODO ? would be better to get 'null' in JS
}

type UserCredentials struct {
	Username  string `json:"username"`
	Email     string `json:"email,omitempty"`
	Password  string `json:"password"`
	DateBirth string `json:"dateBirth,omitempty"`
	Gender    string `json:"gender,omitempty"`
	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`
}

func (u *UserCredentials) CreateUser() (*model.User, error) {
	user := model.User{
		Name:       u.Username,
		Email:      u.Email,
		DateCreate: time.Now(),
		Gender:     u.Gender,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
	}
	var err error

	user.Password, err = bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost) // hash the password
	if err != nil {
		return nil, fmt.Errorf("failed to generate crypto password: %w", err)
	}

	user.DateBirth, err = time.Parse(time.DateOnly, u.DateBirth) // date must by in the format  "2006-01-02"
	if err != nil {
		return nil, fmt.Errorf("failed to parse the date of birth: %w", err)
	}

	return &user, nil
}

func (u *UserCredentials) Validate() string {
	if validateField(u.Username) {
		return "username missing"
	}
	if validateField(u.Email) {
		return "email missing"
	}

	// check email
	// mail.ParseAddress accepts also local domens e.g. witout .(dot)
	address, err := mail.ParseAddress(u.Email)
	if err != nil {
		return "wrong email"
	}
	u.Email = address.Address // in case of full address like "Barry Gibbs <bg@example.com>"
	// the regex allows only Internet emails, e.g. with dot-atom domain (https://www.rfc-editor.org/rfc/rfc5322.html#section-3.4)
	// if !regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`).Match([]byte(email)) {
	// 	return "wrong email"
	// }

	if validateField(u.Password) {
		return "password missing"
	}
	if validateField(u.DateBirth) { // TODO find out which field of the date was empty (year, month, day)
		return "dateBirth missing"
	}
	if validateField(u.Gender) {
		return "gender missing"
	}
	if validateField(u.FirstName) {
		return "First name missing"
	}
	if validateField(u.LastName) {
		return "Last name missing"
	}

	return ""
}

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

func validateField(field string) bool {
	return strings.TrimSpace(field) == "" || field == "undefined"
}
