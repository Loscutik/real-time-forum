package sqlpkg

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"forum/model"
)

func (f *ForumModel) CreateChat(name, chaTtype string, userID int) (int, error) {
	q := `INSERT INTO chats (name, type) VALUES (?,?);`
	res, err := f.DB.Exec(q, name, chaTtype)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	q = `INSERT INTO chat_members (chatID, userID) VALUES (?,?);`
	_, err = f.DB.Exec(q, id, userID)
	if err != nil {
		q = `DELETE FROM chats WHERE id=?`
		_, errDel := f.DB.Exec(q, id)
		if errDel != nil {
			return 0, errDel
		}
		return 0, err
	}

	return int(id), nil
}

/*
inserts a new chatvmessage into DB, returns an ID for the message
*/
func (f *ForumModel) InsertChatMessage(chatID int, authorID int, content string, images []string, dateCreate time.Time) (int, error) {
	var strOfImages sql.NullString
	chatMembersID, err:=f.getChatMembersID(chatID,authorID)
	if err != nil {
		return 0, fmt.Errorf("failed in getting a chatMembersID: %w", err)
	}
	if len(images) != 0 {
		strOfImages.String = strings.Join(images, ",")
		strOfImages.Valid = true
	}
	q := `INSERT INTO chat_messages (content, images, chat_membersID, dateCreate) VALUES (?,?,?,?)`
	res, err := f.DB.Exec(q, content, strOfImages, chatMembersID, dateCreate)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return int(id), nil
}

func (f *ForumModel) getChatMembersID(chatID int, authorID int) (int, error) {
	var id int
	q := `SELECT id FROM chat_members WHERE chatID=? AND userID=? `
	row := f.DB.QueryRow(q, chatID, authorID)

	err := row.Scan(&id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, model.ErrNoRecord
		}
		return 0, err
	}

	return id, nil
}

/*
returns 'messageNumbers' messages with ids less than 'afterId' for the chat with the given 'id'.
The messages are sorted by date of creation.
If afterId and/or messageNumbers is less or equal to 0 it will ignore the conditions.
*/
func (f *ForumModel) GetChatMessages(id int, afterId int, messageNumbers int) (*model.Chat, error) {
	query, arguments := createQuery(id, afterId)

	rows, err := f.DB.Query(query, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	chat := &model.Chat{ID: id}
	authors := make(map[int]*model.User) // to create the user's struct for the author of a messages just once and use in each message the same pointer to the same authors
	messageCounter := 0                  // the number of the last added message

	for rows.Next() {
		err := scanRowToChat(rows, chat)
		if err != nil {
			return nil, err
		}

		determinMessageAuthor(chat, messageCounter, authors)

		messageCounter++
		if messageCounter == messageNumbers {
			break
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return chat, nil
}

/*
creates the query to select chat messages.
Used in the GetChatMessage function.
*/
func createQuery(id int, afterId int) (query string, arguments []any) {
	condition := ` WHERE c.id = ?	`
	arguments = []any{id}

	if afterId > 0 {
		condition = ` AND ms.id < ? `
		arguments = append(arguments, afterId)
	}

	query = `
		SELECT  c.name, c.type, ms.content, ms.images, ms.dateCreate, mb.userID, u.name, u.dateCreate
	    FROM chats c
		LEFT JOIN chat_members mb ON mb.chatID=c.id
	    LEFT JOIN chat_messages ms ON ms.chat_membersID=mb.id 
		LEFT JOIN users u ON u.id=mb.userID	
		` + condition + ` 
		GROUP BY ms.dateCreate;
		`
	return
}

/*
scans a row from a query to the the item of model.Chat.
Used in the GetChatMessage function.
*/
func scanRowToChat(rows *sql.Rows, chat *model.Chat) error {
	author := model.User{}
	message := model.ChatMessage{}
	var images sql.NullString

	// parse the row with fields:
	// SELECT  c.name, c.type, ms.content, ms.images, ms.dateCreate, mb.userID, u.name, u.dateCreate
	err := rows.Scan(&chat.Name, &chat.Type, &message.Content, &images, &message.DateCreate,
		&author.ID, &author.Name, &author.DateCreate,
	)
	message.Images = getImagesArray(images)
	message.Author = &author
	chat.Message = append(chat.Message, message)
	return err
}

/*
checks if the author of the message was found before (in a previouse row),
if it's true replace a pointer to the author to the exintent one.
Used in the GetChatMessage function.
*/
func determinMessageAuthor(chat *model.Chat, lastMessageIndex int, authors map[int]*model.User) {
	// find out if the author in the current row is found before, if yes, keep that previouse one
	author := chat.Message[lastMessageIndex].Author

	if existingAuthor, ok := authors[author.ID]; ok {
		chat.Message[lastMessageIndex].Author = existingAuthor
	} else {
		authors[author.ID] = author
	}
}
