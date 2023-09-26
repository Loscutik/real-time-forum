package sqlpkg

import (
	"fmt"
	"testing"

	"forum/model"
)

func TestGetChatMessagesByUsersIds(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var chat *model.PrivateChat

	f := ForumModel{db}
	fmt.Println("--------------------------------")
	id, name, err := f.GetPrivateChat(2, 3)
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("id=", id)
	if id != 0 {
		chat, err = f.GetPrivateChatMessagesByChatId(id, 0, 3)
		if err != nil {
			t.Fatal(err)
		}
	}
	chat.ID = id
	chat.Name = name
	fmt.Printf("%s\n", chat.String())

	fmt.Println("--------------------------------")
	id, name, err = f.GetPrivateChat(4, 5)
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("id=", id)
	if id != 0 {
		chat, err = f.GetPrivateChatMessagesByChatId(id, 0, 3)
		if err != nil {
			t.Fatal(err)
		}
	}
	chat.ID = id
	chat.Name = name
	fmt.Printf("%s\n", chat.String())

	fmt.Println("--------------------------------")
	id, name, err = f.GetPrivateChat(2, 5)
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("id=", id)
	if id != 0 {
		chat, err = f.GetPrivateChatMessagesByChatId(id, 0, 3)
		if err != nil {
			t.Fatal(err)
		}
	}
	chat.ID = id
	chat.Name = name
	fmt.Printf("%s\n", chat.String())
}
