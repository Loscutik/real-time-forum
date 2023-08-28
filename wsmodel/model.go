package wsmodel

import (
	"encoding/json"
	"errors"
)

var ErrWarningAndKeepConnection = errors.New("Warning")

type UserCredentials struct {
	Username  string `json:"username"`
	Email     string `json:"email,omitempty"`
	Password  string `json:"password"`
	DateBirth string `json:"dateBirth"`
	Gender    string `json:"gender"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Payload struct {
	Result string `json:"result"`
	Data   any    `json:"data"`
}
