package sqlpkg

import (
	"database/sql"

	"forum/model"
)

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
