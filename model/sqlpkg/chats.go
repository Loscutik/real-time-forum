package sqlpkg

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"forum/model"
)

func (f *ForumModel) CreatePrivatChat(userID1, userID2 int) (*model.Chat, error) {
	q := `INSERT INTO chats (name, type) VALUES (?,?);`
	name := fmt.Sprintf("%d-%d", userID1, userID2)
	res, err := f.DB.Exec(q, name, 0)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	chatID := int(id)
	err = f.AddUserToChat(chatID, userID1)
	if err != nil {
		return nil, err
	}
	err = f.AddUserToChat(chatID, userID2)
	if err != nil {
		return nil, err
	}

	return &model.Chat{ID: chatID, Name: name, Type: "0", Message: []model.ChatMessage{}}, nil
}

func (f *ForumModel) AddUserToChat(chatID, userID int) error {
	q := `INSERT INTO chat_members (chatID, userID) VALUES (?,?);`
	_, err := f.DB.Exec(q, chatID, userID)
	if err != nil {
		q = `DELETE FROM chats WHERE id=?`
		_, errDel := f.DB.Exec(q, chatID)
		if errDel != nil {
			return errDel
		}
		return err
	}
	return nil
}

/*
inserts a new chat message into DB, returns an ID for the message
*/
func (f *ForumModel) InsertChatMessage(chatID int, authorID int, content string, images []string, dateCreate time.Time) (int, error) {
	var strOfImages sql.NullString
	chatMembersID, err := f.getChatMembersID(chatID, authorID)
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
func (f *ForumModel) GetChatMessagesByChatId(id int, afterId int, messageNumbers int) (*model.Chat, error) {
	condition, arguments := createConditionSelectMessagesByChatId(id, afterId)
	query := createQuerySelectMessages(condition)
	return f.execQuerySelectMessages(query, arguments, messageNumbers)
}

/*
returns 'messageNumbers' messages with ids less than 'afterId' for the chat of the users with the given id (usrID1, usrID2).
The messages are sorted by date of creation.
If afterId and/or messageNumbers is less or equal to 0 it will ignore the conditions.
*/
func (f *ForumModel) GetChatMessagesByUsersIds(usrID1, usrID2 int, afterId int, messageNumbers int) (*model.Chat, error) {
	condition, arguments := createConditionSelectMessagesByUsersId(usrID1, usrID2, afterId)
	query := createQuerySelectMessages(condition)
	return f.execQuerySelectMessages(query, arguments, messageNumbers)
}

/*
creates a condition for the query to select chat messages.
Used in the GetChatMessagesByChatId function.
*/
func createConditionSelectMessagesByChatId(id int, afterId int) (string, []any) {
	condition := ` WHERE c.id = ? `
	arguments := []any{id}

	if afterId > 0 {
		condition = ` AND ms.id < ? `
		arguments = append(arguments, afterId)
	}
	return condition, arguments
}

/*
creates a condition for the query to select chat messages.
Used in the GetChatMessagesByUsersId function.
*/
func createConditionSelectMessagesByUsersId(usrID1, usrID2 int, afterId int) (string, []any) {
	condition := ` WHERE c.id IN (SELECT chatID FROM chat_members mb WHERE mb.userID=?) 
	                 AND c.id IN (SELECT chatID FROM chat_members mb WHERE mb.userID=?) 
					 AND c.type=0 ` // for privat chats type=0
	arguments := []any{usrID1, usrID2}

	if afterId > 0 {
		condition = ` AND ms.id < ? `
		arguments = append(arguments, afterId)
	}
	return condition, arguments
}

/*
creates the query to select chat messages.
Used in the GetChatMessagesByChatId and GetChatMessagesByUsersId function.
*/
func createQuerySelectMessages(condition string) (query string) {
	query = `
		SELECT  c.id, c.name, c.type, ms.id, ms.content, ms.images, ms.dateCreate, mb.userID, u.name, u.dateCreate, u.gender, u.firstName, u.lastName
	    FROM chats c
		LEFT JOIN chat_members mb ON mb.chatID=c.id
	    LEFT JOIN chat_messages ms ON ms.chat_membersID=mb.id 
		LEFT JOIN users u ON u.id=mb.userID	
		` + condition + ` 
		ORDER BY ms.dateCreate DESC;
		`
	return
}

/*
executes a query to select chat messages.
Used in the GetChatMessage function.
*/
func (f *ForumModel) execQuerySelectMessages(query string, arguments []any, messageNumbers int) (*model.Chat, error) {
	rows, err := f.DB.Query(query, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chat *model.Chat
	authors := make(map[int]*model.User) // to create the user's struct for the author of a messages just once and use in each message the same pointer to the same authors
	messageCounter := 0                  // the number of the last added message

	// if there is at least one row allocate memmory for chat variable - this will allow us to return nil if there are no rows
	if rows.Next() {
		chat = &model.Chat{}
		err := scanRowToChat(rows, chat)
		if err != nil {
			return nil, err
		}

		determinMessageAuthor(chat, messageCounter, authors)

		messageCounter++
	}
	for rows.Next() && messageCounter < messageNumbers {
		err := scanRowToChat(rows, chat)
		if err != nil {
			return nil, err
		}

		determinMessageAuthor(chat, messageCounter, authors)

		messageCounter++
		// if messageCounter == messageNumbers {
		// 	break
		// }
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}
	
	if chat != nil {
		members, err := f.GetChatMembers(chat.ID)
		if errors.Is(err, sql.ErrNoRows) {
			chat.Members = map[int]*model.User{}
		}
		if err != nil {
			return nil, err
		}
		chat.Members = members
	}

	return chat, nil
}

/*
scans a row from a query to the the item of model.Chat.
Used in the execQuerySelectMessages function.
*/
func scanRowToChat(rows *sql.Rows, chat *model.Chat) error {
	author := model.User{}
	message := model.ChatMessage{}
	var images sql.NullString

	// parse the row with fields:
	// SELECT  c.id, c.name, c.type, ms.id, ms.content, ms.images, ms.dateCreate, mb.userID, u.name, u.dateCreate, u.gender, u.firstName, u.lastName
	err := rows.Scan(&chat.ID, &chat.Name, &chat.Type, &message.ID, &message.Content, &images, &message.DateCreate,
		&author.ID, &author.Name, &author.DateCreate, &author.Gender, &author.FirstName, &author.LastName)
	message.Images = getImagesArray(images)
	message.Author = &author
	chat.Message = append(chat.Message, message)
	return err
}

/*
checks if the author of the message was found before (in a previouse row),
if it's true replace a pointer to the author to the exintent one.
Used in the execQuerySelectMessages function.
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

func (f *ForumModel) GetChatMembers(chatID int) (map[int]*model.User, error) {
	q := `SELECT mb.userID, u.name, u.dateCreate, u.gender, u.firstName, u.lastName 
	      FROM chat_members mb  LEFT JOIN users u ON mb.userID=u.id	 WHERE mb.chatID=?  `
	rows, err := f.DB.Query(q, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	members := map[int]*model.User{}

	for rows.Next() {
		user := model.User{}
		// SELECT  mb.userID, u.name, u.dateCreate, u.gender, u.firstName, u.lastName
		err := rows.Scan(&user.ID, &user.Name, &user.DateCreate, &user.Gender, &user.FirstName, &user.LastName)
		if err != nil {
			return nil, err
		}

		members[user.ID] = &user
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return members, nil
}

func (f *ForumModel) DeleteChatMessage(id int) error {
	q := `DELETE FROM chat_messages WHERE id=?`
	_, err := f.DB.Exec(q, id)
	if err != nil {
		return err
	}
	return nil
}
