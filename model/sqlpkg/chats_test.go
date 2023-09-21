package sqlpkg

import (
	"fmt"
	"testing"
)

func TestGetChatMesssages(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("--------------------------------")
	chat, err := f.GetChatMessagesByChatId(1, 20, 3)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("%s\n", chat.String())
}

func TestGetChatMessagesByUsersIds(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("--------------------------------")
	chat, err := f.GetChatMessagesByUsersIds(2, 4, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("%s\n", chat.String())
}
