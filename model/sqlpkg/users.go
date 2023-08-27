package sqlpkg

import (
	"database/sql"
	"errors"
	"time"

	"forum/model"
)

/*
returns list of all users in DB
*/
func (f *ForumModel) GetUsers() ([]*model.User, error) {
	q := `SELECT id, name, dateCreate FROM users`

	rows, err := f.DB.Query(q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*model.User
	for rows.Next() {
		user := &model.User{}
		err := rows.Scan(&user.ID, &user.Name, &user.DateCreate)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

/*
returns a user from DB by ID
*/
func (f *ForumModel) GetUserByID(id int) (*model.User, error) {
	q := `SELECT u.id, u.name, u.email, u.password, u.dateCreate, s.uuid, s.expirySession 
	      FROM users u LEFT JOIN usersessions s ON u.id=s.userID WHERE u.id=?`

	user := &model.User{}
	var uuidInDB sql.NullString
	var expirySessionInDB sql.NullTime
	row := f.DB.QueryRow(q, id)
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.DateCreate, &uuidInDB, &expirySessionInDB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNoRecord
		}
		return nil, err
	}

	user.Uuid = uuidInDB.String
	user.ExpirySession=expirySessionInDB.Time
	return user, nil
}

/*
returns a user from DB by the name
*/
func (f *ForumModel) GetUserByName(name string) (*model.User, error) {
	q := `SELECT u.id, u.name, u.email, u.password, u.dateCreate, s.uuid, s.expirySession 
	      FROM users u LEFT JOIN usersessions s ON u.id=s.userID
		  WHERE u.name=?`

	user := &model.User{}
	var uuidInDB sql.NullString
	var expirySessionInDB sql.NullTime
	row := f.DB.QueryRow(q, name)
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.DateCreate, &uuidInDB, &expirySessionInDB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNoRecord
		}

		return nil, err
	}
	
	user.Uuid = uuidInDB.String
	user.ExpirySession=expirySessionInDB.Time
	
	return user, nil
}

/*
returns a user from DB by the email
*/
func (f *ForumModel) GetUserByEmail(email string) (*model.User, error) {
	q := `SELECT u.id, u.name, u.email, u.password, u.dateCreate, s.uuid, s.expirySession 
	      FROM users u LEFT JOIN usersessions s ON u.id=s.userID 
		  WHERE u.email=?`

	user := &model.User{}
	var uuidInDB sql.NullString
	var expirySessionInDB sql.NullTime
	row := f.DB.QueryRow(q, email)
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.DateCreate, &uuidInDB, &expirySessionInDB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNoRecord
		}
		return nil, err
	}
	
	user.Uuid = uuidInDB.String
	user.ExpirySession=expirySessionInDB.Time
	
	return user, nil
}

/*
returns a user from DB by the email
*/
func (f *ForumModel) GetUserByUUID(uuid string) (*model.User, error) {
	q := `SELECT u.id, u.name, u.email, u.dateCreate, s.uuid, s.expirySession 
	FROM  users u INNER JOIN usersessions s ON u.id=s.userID WHERE s.uuid=?`

	user := &model.User{}
	var uuidInDB sql.NullString
	var expirySessionInDB sql.NullTime
	row := f.DB.QueryRow(q, uuid)
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.DateCreate, &uuidInDB, &expirySessionInDB)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNoRecord
		}
		return nil, err
	}
	
	user.Uuid = uuidInDB.String
	user.ExpirySession=expirySessionInDB.Time

	return user, nil
}

/*
inserts the new user into DB. It doesn't do any check of unique data. But if DB have some restricts, it will return an error
*/
func (f *ForumModel) InsertUser(name, email string, password []byte, dateCreate time.Time) (int, error) {
	q := `INSERT INTO users (name, email, password, dateCreate) VALUES (?,?,?,?)`
	res, err := f.DB.Exec(q, name, email, password, dateCreate)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}
	return int(id), nil
}

/*
adds a session uuid to the user with the given ID
*/
func (f *ForumModel) AddUsersSession(id int, uuid string, expirySession time.Time) error {
	q := `INSERT INTO usersessions (userID, uuid,expirySession,agent) VALUES (?,?,?,?)`
	_, err := f.DB.Exec(q, id, uuid, expirySession, "" )
	if err != nil {
		return err
	}

	return nil
}

/*
deletes the user's session uuid
*/
func (f *ForumModel) DeleteUsersSession(uuid string) error {
	q := `DELETE FROM usersessions WHERE uuid=?`
	res, err := f.DB.Exec(q, uuid)
	if err != nil {
		return err
	}

	return f.checkUnique(res)
}

/*
check if a user with the given name exists,  returns nil only if there is exactly one user
*/
func (f *ForumModel) CheckUserByName(name string) error {
	err := f.checkExisting("users", "name", name)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrNoRecord
	}
	return err
}

/*
check if a user with the given email exists, returns nil only if there is exactly one user
*/
func (f *ForumModel) CheckUserByEmail(email string) error {
	err := f.checkExisting("users", "email", email)
	if errors.Is(err, sql.ErrNoRows) {
		return model.ErrNoRecord
	}
	return err
}

/*
adds the user to DB
*/
func (f *ForumModel) AddUser(name, email string, password []byte, dateCreate time.Time) (*model.User, error) {
	id, err := f.InsertUser(name, email, password, dateCreate)
	if err != nil {
		errUnique := f.CheckUserByName(name)
		if errUnique == nil {
			return nil, model.ErrUniqueUserName
		}
		errUnique = f.CheckUserByEmail(email)
		if errUnique == nil {
			return nil, model.ErrUniqueUserEmail
		}
	}
	user:=model.User{
		ID: id,
		Name: name, 
		Email: email, 
		DateCreate: dateCreate,
	}

	return &user, nil
}

/*
changes an email of the user with the given id
*/
func (f *ForumModel) ChangeUsersEmail(id int, email string) error {
	err:= f.changeUsersField(id, "email", email)
	if err != nil {
		errUnique := f.CheckUserByEmail(email)
		if errUnique == nil {
			return model.ErrUniqueUserEmail
		}
	}
	return err
}

/*
changes a password of the user with the given id
*/
func (f *ForumModel) ChangeUsersPassword(id int, password string) error {
	return f.changeUsersField(id, "password", password)
}

/*
changes a field in the users table for the user with the given id
*/
func (f *ForumModel) changeUsersField(id int, field, value string) error {
	q := `UPDATE users SET ` + field + `=? WHERE id=?`
	res, err := f.DB.Exec(q, value, id)
	if err != nil {
		return err
	}

	return f.checkUnique(res)
}
