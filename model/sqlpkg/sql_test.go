package sqlpkg

import (
	"fmt"
	"testing"
	"time"

	"forum/model"

	"github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

const DBPath = "../../forumDB.db"

func TestCreateDB(t *testing.T) {
	admin := model.User{
		ID:        1,
		Name:      "admin",
		Email:     "admin@forum.com",
		Password:  []byte("admin"),
		DateBirth: time.Date(2001, time.January, 1, 0, 0, 0, 0, time.UTC),
		Gender:    "They",
		FirstName: "AD",
		LastName:  "MIN",
	}
	db, err := CreateDB("test.db", &admin)
	// db, err := OpenDB(DBPath,"webuser","webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	f := ForumModel{db}

	uss, err := f.GetUsers()
	if err != nil {
		t.Fatal(err)
	}

	for _, us := range uss {
		fmt.Println(us)
	}
	fmt.Println("------------")

	user := model.User{
		Name:  "test11",
		Email: "test1@email",
		DateCreate: time.Date(2023, time.March, 3, 12, 12, 21, 0, time.UTC),
		DateBirth:  time.Date(2003, time.March, 3, 12, 12, 21, 0, time.UTC),
		Gender:     "He",
		FirstName:  "John",
		LastName:   "Test",
	}
	user.Password, _ = bcrypt.GenerateFromPassword([]byte("pass"), bcrypt.DefaultCost) // hash the password

	id, err := f.InsertUser(&user)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("--id=%d-----\n", id)
	fmt.Println("------------")
	uss, err = f.GetUsers()
	if err != nil {
		t.Fatal(err)
	}

	for _, us := range uss {
		fmt.Println(us)
	}
	fmt.Println("----end-----")
}

func TestDeletePost(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	f := ForumModel{db}

	q := `DELETE FROM posts  WHERE id=3`
	res, err := f.DB.Exec(q)
	if err != nil {
		t.Fatal(err)
	}

	postID, err := res.RowsAffected()
	if err != nil {
		t.Fatal(err)
	}

	fmt.Printf("---id=%d-------\n", postID)
}

func TestInsertPost(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	f := ForumModel{db}

	id, err := f.InsertPost("theme1", "it's content1", []string{}, 1, time.Date(2023, time.March, 7, 12, 12, 21, 0, time.UTC), []int{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}

	fmt.Printf("---id=%d-------\n", id)
}

func TestLikes(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	f := ForumModel{db}

	fmt.Println("--insert 2,5 - true --")
	id, err := f.InsertPostLike(2, 5, true)
	if err != nil {
		t.Fatal(err)
	}
	err = f.printLikes("posts_likes")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("--update 2,5->false--")
	err = f.UpdatePostLike(id, false)
	if err != nil {
		t.Fatal(err)
	}
	err = f.printLikes("posts_likes")
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("--delete 2,5--")
	err = f.DeletePostLike(id)
	if err != nil {
		t.Fatal(err)
	}
	err = f.printLikes("posts_likes")
	if err != nil {
		t.Fatal(err)
	}
}

func TestGetLikes(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	f := ForumModel{db}

	fmt.Println("--get likes for post 2--")
	likes, err := f.GetPostLikes(2)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("%v\n", likes)

	fmt.Println("--get likes for post 3 by user 2--")
	id, like, err := f.GetUsersPostLike(2, 3)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("id= %d, like=%v\n", id, like)
	/*
		fmt.Println("--get likes for post 1 by user 2 (no)--")
		id,like, err = f.GetUsersPostLike(2,1)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Printf("id= %d, like=%v\n",id, like)
	*/
	fmt.Println("--get likes for post 1 by user 3 (no)--")
	id, like, err = f.GetUsersPostLike(3, 1)
	fmt.Printf("err=%v, type err - %T\n", err, err)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("id= %d, like=%v\n", id, like)
}

func (f *ForumModel) printLikes(table string) error {
	q := `SELECT * FROM ` + table

	rows, err := f.DB.Query(q, table)
	if err != nil {
		return err
	}
	defer rows.Close()
	fmt.Printf("--id--\t--userID--\t--messageID--\t--like--\t\n")
	for rows.Next() {
		var id, userID, postID int
		var like bool
		err := rows.Scan(&id, &userID, &postID, &like)
		if err != nil {
			return err
		}
		fmt.Printf("  %d  \t    %d   \t    %d    \t\t  %v\n", id, userID, postID, like)
	}

	if err := rows.Err(); err != nil {
		return err
	}

	return nil
}

func TestGetPosts(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("--get posts--")

	filter := &model.Filter{
		AuthorID:      0,
		CategoryID:    nil,
		LikedByUserID: 0,
	}
	posts, err := f.GetPosts(filter, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts author 2--")
	filter = &model.Filter{
		AuthorID:      2,
		CategoryID:    nil,
		LikedByUserID: 0,
	}
	posts, err = f.GetPosts(filter, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts category 2--")
	filter = &model.Filter{
		AuthorID:      0,
		CategoryID:    []int{2},
		LikedByUserID: 0,
	}
	posts, err = f.GetPosts(filter, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts liked by user 1--")
	filter = &model.Filter{
		AuthorID:      0,
		CategoryID:    nil,
		LikedByUserID: 1,
	}
	posts, err = f.GetPosts(filter, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}
	fmt.Println("--get posts by author 1 category 2--")
	filter = &model.Filter{
		AuthorID:      1,
		CategoryID:    []int{2},
		LikedByUserID: 0,
	}
	posts, err = f.GetPosts(filter, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts liked by user 1 category 2--")
	filter = &model.Filter{
		AuthorID:      0,
		CategoryID:    []int{2},
		LikedByUserID: 1,
	}
	posts, err = f.GetPosts(filter, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts category 1,2--")
	filter = &model.Filter{
		AuthorID:      0,
		CategoryID:    []int{1, 2},
		LikedByUserID: 0,
	}
	posts, err = f.GetPosts(filter, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}
}

func TestGetPostsByCategory(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("--get posts cat 2--")

	posts, err := f.GetPostsByCategory(2, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts cat 0--")

	posts, err = f.GetPostsByCategory(0, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}
}

func TestGetPostsLikedByUser(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("--get liked by user 1 --")

	posts, err := f.GetPostsLikedByUser(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get posts liked by user 2 --")

	posts, err = f.GetPostsLikedByUser(2)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}

	fmt.Println("--get liked by user 0 --")

	posts, err = f.GetPostsLikedByUser(0)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range posts {
		fmt.Printf("%s\n", post.String())
	}
}

func TestGetPostByDI(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("--get post 1--")

	post, err := f.GetPostByID(1, 0)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("%s\n", post.String())

	fmt.Println("--get post 3--")

	post, err = f.GetPostByID(3, 0)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Printf("%s\n", post.String())
}

func TestInsertComment(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	f := ForumModel{db}

	id, err := f.InsertComment(2, "comment 2 tto post 2", []string{}, 1, time.Date(2023, time.March, 8, 12, 12, 21, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}

	fmt.Printf("---id=%d-------\n", id)
}

func TestAddUserSession(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("--- add a session to the user 1 ---")
	fmt.Println(f.AddUsersSession(1, "ses1", time.Now()))
	fmt.Println("--- add a session to the user 10(not existing) ---")
	fmt.Println(f.AddUsersSession(10, "ses1", time.Now()))
}

func TestDeleteUsersSession(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("--- delete the session ses1 ---")
	fmt.Println(f.DeleteUsersSession("ses1"))
	fmt.Println("--- delete the session d8ce41bc-a504-4c4d-9285-c560a4bcaa7b ---")
	fmt.Println(f.DeleteUsersSession("d8ce41bc-a504-4c4d-9285-c560a4bcaa7b"))
}

func TestInsertUser(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	user := model.User{
		Name:       "ussertest1",
		Email:      "emailt1@email",
		DateCreate: time.Now(),
		DateBirth:  time.Date(2001, time.March, 3, 12, 12, 21, 0, time.UTC),
		Gender:     "He",
		FirstName:  "John",
		LastName:   "First",
	}
	user.Password, _ = bcrypt.GenerateFromPassword([]byte("pass"), bcrypt.DefaultCost) // hash the password


	fmt.Println("--- add a user with the existing name ---")
	n, err := f.InsertUser(&user)
	fmt.Printf("n= %d, err= %v\n", n, err)

	user = model.User{
		Name:       "usserAdd",
		Email:      "emailtAdd@email",
		DateCreate: time.Now(),
		DateBirth:  time.Date(2002, time.March, 3, 12, 12, 21, 0, time.UTC),
		Gender:     "He",
		FirstName:  "John",
		LastName:   "second",
	}
	user.Password, _ = bcrypt.GenerateFromPassword([]byte("pass"), bcrypt.DefaultCost) // hash the password

	id, err := f.AddUser(&user)
	fmt.Printf("user= %v, err= %v\n", id, err)
}

func TestGetUserByUUID(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("------")
	u, err := f.GetUserByUUID("d8ce41bc-a504-4c4d-9285-c560a4bcaa7b")
	fmt.Printf("user= %v, \nerr= %v\n", u, err)

	fmt.Println("---no that session---")
	u, err = f.GetUserByUUID("d8ce41bc-a504-4c4d-9285-c560a4b")
	fmt.Printf("user= %v, \nerr= %v\n", u, err)
}

func TestGetUserByID(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("---id 2---")
	u, err := f.GetUserByID(2)
	fmt.Printf("user= %v, \nerr= %v\n", u, err)

	fmt.Println("---id 4---")
	u, err = f.GetUserByID(4)
	fmt.Printf("user= %v, \nerr= %v\n", u, err)
}

func TestGetUserByName(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("---name test1---")
	u, err := f.GetUserByName("test1")
	fmt.Printf("user= %v, \nerr= %v\n", u, err)

	fmt.Println("---name test4---")
	u, err = f.GetUserByName("test4")
	fmt.Printf("user= %v, \nerr= %v\n", u, err)
}

func TestGetUserByEmail(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	f := ForumModel{db}

	fmt.Println("---Email test1---")
	u, err := f.GetUserByEmail("test1@forum")
	fmt.Printf("user= %v, \nerr= %v\n", u, err)

	fmt.Println("---Email test4---")
	u, err = f.GetUserByEmail("test@ff.f4")
	fmt.Printf("user= %v, \nerr= %v\n", u, err)
}

func TestAuthenDB(t *testing.T) {
	db, err := OpenDB(DBPath, "webuser", "webuser") // open as not admin
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var sqlconn *sqlite3.SQLiteConn
	err = sqlconn.AuthUserAdd("webuser1", "webuser", false)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("----end-----")
}
