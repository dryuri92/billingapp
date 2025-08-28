package db

import (
	"fmt"

	"encore.dev/storage/sqldb"
)

var (
	BillingDB = sqldb.NewDatabase("billing", sqldb.DatabaseConfig{
		Migrations: "./migrations",
	})
)

func Prepare() {
	fmt.Println("db is prepared")
}
