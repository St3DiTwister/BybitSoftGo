package mysql

import (
	"BybitSoft/internal/storage/server"
	"database/sql"
	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
)

type Storage struct {
	db *sql.DB
}

func Access() bool {
	type softAccess struct {
		id     int
		access string
	}
	cfg := mysql.Config{
		User:   "st3ditwister",
		Passwd: "15162342qwe",
		Net:    "tcp",
		Addr:   "185.219.41.110:3306",
		DBName: "reserve",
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
	res, err := db.Query("SELECT * FROM softAccess where id=1")
	sa := softAccess{}
	res.Next()
	err = res.Scan(&sa.id, &sa.access)
	if err != nil {
		return false
	}
	if sa.access == "true" {
		return true
	} else {
		return false
	}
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
