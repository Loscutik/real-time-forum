package application

import (
	"encoding/json"
	"fmt"
	"log"

	"forum/controllers/chat"
	"forum/logger"
	"forum/model"
	"forum/model/sqlpkg"
	"forum/view"

	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
)

type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type Payload struct {
	Result string `json:"result"`
	Data   any    `json:"data"`
}

type Application struct {
	ErrLog    *log.Logger
	InfoLog   *log.Logger
	View      *view.View
	Chats     map[string]*chat.Hub
	ForumData *sqlpkg.ForumModel
	Upgrader  websocket.Upgrader
}

func New() (*Application, error) {
	var application Application
	var err error
	application.ErrLog, application.InfoLog = logger.CreateLoggers()

	application.View, err = view.New("index.html")
	if err != nil {
		return &application, err
	}

	application.Chats = make(map[string]*chat.Hub)
	application.Chats["test9999"] = chat.NewHub()

	application.Upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}

	return &application, nil
}

func (app *Application) CreateDB(fileName string) error {
	hashPassword, err := bcrypt.GenerateFromPassword([]byte(model.ADM_PASS), 8)
	if err != nil {
		return fmt.Errorf("password crypting failed: %v", err)
	}
	db, err := sqlpkg.CreateDB(fileName, model.ADM_NAME, model.ADM_EMAIL, string(hashPassword))
	if err != nil {
		return fmt.Errorf("creating DB faild: %v", err)
	}
	app.ForumData = &sqlpkg.ForumModel{DB: db}
	app.InfoLog.Printf("DB has been created")
	return nil
}

func (app *Application) FillTestDB(path string) error {
	hashPassword1, err := bcrypt.GenerateFromPassword([]byte("test1"), 8)
	if err != nil {
		return fmt.Errorf("password crypting failed: %v", err)
	}
	hashPassword2, err := bcrypt.GenerateFromPassword([]byte("test2"), 8)
	if err != nil {
		return fmt.Errorf("password crypting failed: %v", err)
	}
	app.InfoLog.Println("DB has been filled by examles of data")
	return app.ForumData.FillInDB(path, string(hashPassword1), string(hashPassword2))
}
