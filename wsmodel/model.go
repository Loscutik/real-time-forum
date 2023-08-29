package wsmodel

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/mail"
	"time"

	"forum/model"

	"golang.org/x/crypto/bcrypt"
)

var ErrWarningAndKeepConnection = errors.New("Warning")

type UserCredentials struct {
	Username  string `json:"username"`
	Email     string `json:"email,omitempty"`
	Password  string `json:"password"`
	DateBirth string `json:"dateBirth,omitempty"`
	Gender    string `json:"gender,omitempty"`
	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`
}

type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Payload struct {
	Result string `json:"result"`
	Data   any    `json:"data"`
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
		return nil, fmt.Errorf("failed to generate crypto password: %v", err)
	}

	user.DateBirth, err = time.Parse(time.DateOnly, u.DateBirth) // date must by in the format  "2006-01-02"
	if err != nil {
		return nil, fmt.Errorf("failed to parse the date of birth: %v", err)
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
	u.Email = address.Address //in case of full address like "Barry Gibbs <bg@example.com>"
	// the regex allows only Internet emails, e.g. with dot-atom domain (https://www.rfc-editor.org/rfc/rfc5322.html#section-3.4)
	// if !regexp.MustCompile(`\b[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}\b`).Match([]byte(email)) {
	// 	return "wrong email"
	// }

	if validateField(u.Password) {
		return "password missing"
	}
	if validateField(u.DateBirth) {
		return "dateBirth missing"
	}
	if validateField(u.Gender) {
		return "gender missing"
	}
	if validateField(u.FirstName) {
		return "firstName missing"
	}
	if validateField(u.LastName) {
		return "lastName missing"
	}

	return ""
}

func validateField(field string) bool {
	return field == "" || field == "undefined"
}
