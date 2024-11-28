package mysql

import (
	"BybitSoft/internal/storage/server"
	"database/sql"
	"fmt"
	"golang.org/x/crypto/ssh"

	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
	"time"
)

type Storage struct {
	db *sql.DB
}

func createSSHClient(user, password, host string, port int) (*ssh.Client, error) {
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	address := fmt.Sprintf("%s:%d", host, port)
	conn, err := ssh.Dial("tcp", address, config)
	if err != nil {
		return nil, fmt.Errorf("failed to dial: %w", err)
	}

	return conn, nil
}

func SqlCheckAccess(uuid string) (bool, error) {
	cfg := mysql.Config{
		User:         "soft",
		Passwd:       "8SSNvm3xYlMz3nO",
		Net:          "tcp",
		Addr:         "91.142.75.131",
		DBName:       "Accesses",
		Timeout:      15 * time.Second,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}
	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return false, err
	}
	defer db.Close()

	pingErr := db.Ping()
	if pingErr != nil {
		return false, pingErr
	}

	query := "SELECT COUNT(UUID) FROM BybitSoft WHERE UUID = ?"
	var count int
	err = db.QueryRow(query, uuid).Scan(&count)
	if err != nil {
		return false, err
	}

	return count == 1, nil
}

func NewVersionExists(currentVersion string) bool {
	type softVersion struct {
		version string
	}

	cfg := mysql.Config{
		User:                 "user",
		Passwd:               "mGhnxJ72e5CI79M8Ir",
		Net:                  "tcp",
		Addr:                 "79.133.183.98:3306",
		DBName:               "Additional_information",
		AllowNativePasswords: true,
	}

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return false
	}
	defer db.Close()
	pingErr := db.Ping()
	if pingErr != nil {
		return false
	}
	res, err := db.Query("SELECT `version` FROM soft_version where soft_name='BybitSoft'")
	sa := softVersion{}
	res.Next()
	err = res.Scan(&sa.version)
	if err != nil {
		return false
	}
	if sa.version != currentVersion {
		server.DownloadNewVersion(sa.version)
		return true
	}

	return false
}
