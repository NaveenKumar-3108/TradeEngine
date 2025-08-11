package db

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

type DatabaseType struct {
	Server   string
	Port     int
	User     string
	Password string
	Database string
	DBType   string
	DB       string
}

type AllUsedDatabases struct {
	Postgres DatabaseType
}

func LocalPostgresDbConnect(pDBtype string) (*sql.DB, error) {
	lDbDetails := new(AllUsedDatabases)
	lDbDetails.Init()

	var lDataBaseConnection DatabaseType
	lConnString := ""
	lLocalDBtype := ""

	if pDBtype == lDbDetails.Postgres.DB {
		lDataBaseConnection = lDbDetails.Postgres
		lLocalDBtype = lDbDetails.Postgres.DBType
	}
	log.Println(lDbDetails.Postgres, "postgres config", pDBtype)

	if lLocalDBtype == "postgres" {
		lConnString = fmt.Sprintf(
			"postgres://%s:%s@%s:%d/%s?sslmode=disable",
			lDataBaseConnection.User,
			lDataBaseConnection.Password,
			lDataBaseConnection.Server,
			lDataBaseConnection.Port,
			lDataBaseConnection.Database,
		)
	} else {
		log.Println("DB details not found")
		return nil, fmt.Errorf("unsupported DB type: %s", pDBtype)
	}

	lDBCon, lErr := sql.Open("postgres", lConnString)
	if lErr != nil {
		log.Println("Invalid DB Details")
		return nil, fmt.Errorf("invalid DB details: %w", lErr)
	}

	if err := lDBCon.Ping(); err != nil {
		log.Println("Cannot connect to DB")
		return nil, fmt.Errorf("cannot connect to database: %w", err)
	}

	return lDBCon, nil
}
