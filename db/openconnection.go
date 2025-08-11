package db

import (
	"database/sql"
	"log"
)

var GDBConnection *sql.DB

func BuildConnection() error {
	var lErr error
	GDBConnection, lErr = LocalPostgresDbConnect(PostgreSQL)
	if lErr != nil {
		log.Println("Error in DB connect")
		return lErr
	}
	return nil
}
