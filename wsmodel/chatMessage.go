package wsmodel

import (
	"time"

	"forum/model"
)

type ChatMessage struct {
	MessageText string      `json:"messageText"`
	Author      *model.User `json:"author,omitempty"`
	Date        time.Time   `json:"date"`
}

func (m *ChatMessage) Validate() string {
	if m.Date.Before(time.Date(2003, time.September, 1, 0, 0, 0, 0, time.UTC)) {
		return "Date is too old"
	}
	if isEmpty(m.MessageText) {
		return "text is missing"
	}

	return ""
}
