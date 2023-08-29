package wsmodel

import (
	"testing"
	"time"

	"forum/model"
)

func TestValidate(t *testing.T) {
	UCs := []UserCredentials{
		{
			Username:  "usserAdd",
			Email:     "emailtAdd@email",
			Password: "pass",
			DateBirth: "2002-03-03",
			Gender:    "He",
			FirstName: "John",
			LastName:  "second",
		},
		{
			Username:  "",
			Email:     "emailtAdd@email",
			Password: "pass",
			DateBirth: "2002-03-03",
			Gender:    "He",
			FirstName: "John",
			LastName:  "second",
		},
		{
			Username:  "usserAdd",
			Email:     "",
			Password: "pass",
			DateBirth: "2002-03-03",
			Gender:    "He",
			FirstName: "John",
			LastName:  "second",
		},
		{
			Username:  "usserAdd",
			Email:     "emailtAdd@email",
			Password: "",
			DateBirth: "2002-03-03",
			Gender:    "He",
			FirstName: "John",
			LastName:  "second",
		},
		{
			Username:  "usserAdd",
			Email:     "emailtAdd@email",
			Password: "pass",
			DateBirth: "",
			Gender:    "He",
			FirstName: "John",
			LastName:  "second",
		},
		{
			Username:  "usserAdd",
			Email:     "emailtAdd@email",
			Password: "pass",
			DateBirth: "2002-03-03",
			Gender:    "",
			FirstName: "John",
			LastName:  "second",
		},
		{
			Username:  "usserAdd",
			Email:     "emailtAdd@email",
			Password: "pass",
			DateBirth: "2002-03-03",
			Gender:    "He",
			FirstName: "",
			LastName:  "second",
		},
		{
			Username:  "usserAdd",
			Email:     "emailtAdd@email",
			Password: "pass",
			DateBirth: "2002-03-03",
			Gender:    "He",
			FirstName: "John",
			LastName:  "",
		},
		{
			Username:  "usserAdd",
			Email:     "emailtAddemail",
			Password: "pass",
			DateBirth: "2002-03-03",
			Gender:    "He",
			FirstName: "John",
			LastName:  "second",
		},
	}

	message := []string{
		"",
		"username missing",
		"email missing",
		"password missing",
		"dateBirth missing",
		"gender missing",
		"firstName missing",
		"lastName missing",
		"wrong email",
	}

	for i := 0; i < len(UCs); i++ {
		res := UCs[i].Validate()
		if res != message[i] {
			t.Fatalf("# %d: result is\n%s\n, but expected to be\n%s\n", i, res, message[i])
		}
	}
}

func TestCreateUser(t *testing.T) {
	userExpected := model.User{
		Name:       "usserAdd",
		Email:      "emailtAdd@email",
		DateCreate: time.Now(),
		DateBirth:  time.Date(2002, time.March, 3, 0, 0, 0, 0, time.UTC),
		Gender:     "He",
		FirstName:  "John",
		LastName:   "second",
	}

	uc := &UserCredentials{
		Username:  "usserAdd",
		Email:     "emailtAdd@email",
		DateBirth: "2002-03-03",
		Gender:    "He",
		FirstName: "John",
		LastName:  "second",
	}
	user, err := uc.CreateUser()
	if err != nil {
		t.Fatalf("err is %s\n", err)
	}
	if userExpected.Name != user.Name || userExpected.Email != user.Email || userExpected.DateBirth != user.DateBirth || userExpected.Gender != user.Gender || userExpected.FirstName != user.FirstName || userExpected.LastName != user.LastName {
		t.Fatalf("result is\n%s\n, but expected to be\n%s\n", user, &userExpected)
	}
}
