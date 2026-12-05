package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

func removeExistingDb(dbName string) error {
	err := os.Remove(dbName)

	if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return nil
}

func createUsersTable(db *sql.DB) error {
	const ddl = `
		CREATE TABLE IF NOT EXISTS users (
		    id INTEGER PRIMARY KEY AUTOINCREMENT,
		    name TEXT NOT NULL,
		    email TEXT NOT NULL UNIQUE,
		    hashed_password BLOB NOT NULL,
		    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		);`

	_, err := db.Exec(ddl)

	return err

}

func hashPassword(password string) ([]byte, error) {
	trimmedPassword := strings.TrimSpace(password)

	if trimmedPassword == "" {
		return nil, errors.New("password not specified")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	if err != nil {
		return nil, err
	}

	return hashedPassword, nil
}

var validEmail = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

func validateEmail(email string) error {
	if !validEmail.MatchString(email) {
		return errors.New("email does not appear to be in correct format")
	}

	return nil
}

type userDTO struct {
	id        int
	name      string
	email     string
	createdAt time.Time
}

func createUser(name, email, password string, db *sql.DB) (*userDTO, error) {
	trimmedName := strings.TrimSpace(name)

	if trimmedName == "" {
		return nil, errors.New("name not specified")
	}

	trimmedEmail := strings.TrimSpace(email)

	if trimmedEmail == "" {
		return nil, errors.New("email not specified")
	}

	err := validateEmail(trimmedEmail)

	if err != nil {
		return nil, err
	}

	hashedPassword, err := hashPassword(password)

	if err != nil {
		return nil, err
	}

	const stmt = `INSERT INTO users (name, email, hashed_password) VALUES (?, ?, ?)`
	result, err := db.Exec(stmt, trimmedName, trimmedEmail, hashedPassword)

	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()

	if err != nil {
		return nil, err
	}

	user, err := getUser(int(id), db)

	if err != nil {
		return nil, err
	}

	return user, nil
}

type UserNotFoundError struct {
	id int
}

func (err *UserNotFoundError) Error() string {
	return fmt.Sprintf("user not found: %d", err.id)
}

func getUser(id int, db *sql.DB) (*userDTO, error) {
	const stmt = `SELECT id, name, email, created_at FROM users where id = ?`
	row := db.QueryRow(stmt, id)

	var dto userDTO
	err := row.Scan(&dto.id, &dto.name, &dto.email, &dto.createdAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, &UserNotFoundError{id: id}
	}

	if err != nil {
		return nil, err
	}

	return &dto, nil
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (err error) {
	dbName := "sqlite3example.db"
	err = removeExistingDb(dbName)

	if err != nil {
		return err
	}

	db, err := sql.Open("sqlite3", dbName)

	if err != nil {
		return err
	}

	defer func() {
		closeErr := db.Close()

		if closeErr != nil {
			err = errors.Join(err, closeErr)
			return
		}

		log.Println("db closed")
	}()

	err = db.Ping()

	if err != nil {
		return err
	}

	log.Println("connected to db")

	err = createUsersTable(db)

	if err != nil {
		return err
	}

	log.Println("users table created")

	for i := 1; i <= 10; i++ {
		name := fmt.Sprintf("farooq-%d", i)
		email := fmt.Sprintf("%s@foo.com", name)
		password := fmt.Sprintf("%s%s", name, email)
		user, err := createUser(name, email, password, db)

		if userNotFound, ok := errors.AsType[*UserNotFoundError](err); ok {
			log.Printf("no user with id %d", userNotFound.id)
		} else if err != nil {
			log.Printf("could not create user: %v", err)
		}

		if err != nil {
			continue
		}

		log.Printf("user created: id=%d;name=%s;email=%s;createdAt=%s",
			user.id, user.name, user.email, user.createdAt.Format(time.RFC3339))

		time.Sleep(1 * time.Second)
	}

	return nil
}
