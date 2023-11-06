package sqlite

import (
	"BybitSoft/internal/storage"
	"database/sql"
	"errors"
	"fmt"
	"github.com/mattn/go-sqlite3"
)

type Storage struct {
	db *sql.DB
}

func New() (*Storage, error) {
	const op = "storage.sqlite.New"
	db, err := sql.Open("sqlite3", "storage/storage.db")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	stmt, err := db.Prepare(`
		CREATE TABLE IF NOT EXISTS accounts (
		    id    integer not null
        		constraint accounts_pk
            		primary key autoincrement,
    		email text    not null
				constraint accounts_pk2
				unique,
    		type  text    not null
		)
		`)

	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	_, err = stmt.Exec()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) Close() {
	err := s.db.Close()
	if err != nil {
		return
	}
}

func (s *Storage) SaveAccount(email, typeAccount string) (int64, error) {
	const op = "storage.sqlite.SaveAccount"
	stmt, err := s.db.Prepare("INSERT INTO accounts(email, type) VALUES (?, ?)")
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	res, err := stmt.Exec(email, typeAccount)
	if err != nil {
		var sqliteErr sqlite3.Error
		if errors.As(err, &sqliteErr) && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
			return 0, fmt.Errorf("%s:%w", op, storage.ErrAccountExists)
		}
		return 0, fmt.Errorf("%s:%w", op, err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: failed to get last insert id: %w", op, err)
	}

	return id, nil
}

func (s *Storage) GetAccountType(email string) (string, error) {
	const op = "storage.sqlite.GetAccountType"

	stmt, err := s.db.Prepare("SELECT type FROM accounts WHERE email=?")
	if err != nil {
		return "", fmt.Errorf("%s:%w", op, err)
	}

	var resType string
	err = stmt.QueryRow(email).Scan(&resType)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("%s:%w", op, storage.ErrAccountNotFound)
	}
	if err != nil {
		return "", fmt.Errorf("%s: execute statement: %w", op, err)
	}

	return resType, nil
}
