package wsmodel

import (
	"encoding/json"
	"errors"
)

var ErrWarningAndKeepConnection = errors.New("Warning")

type UserCredentials struct {
	Username string `json:"username"`
	Email    string `json:"email,omitempty"`
	Password string `json:"password"`
}

type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Payload struct {
	Result string `json:"result"`
	Data   any    `json:"data"`
}
