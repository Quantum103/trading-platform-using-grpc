package main

import (
	"errors"
	"flag"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var dbUser, dbPassword, dbHost, dbPort, dbName, migrationPath, migrationTable string

	flag.StringVar(&dbUser, "db-user", "", "database user")
	flag.StringVar(&dbPassword, "db-password", "", "database password")
	flag.StringVar(&dbHost, "db-host", "localhost", "database host")
	flag.StringVar(&dbPort, "db-port", "3306", "database port")
	flag.StringVar(&dbName, "db-name", "", "database name")
	flag.StringVar(&migrationPath, "migration-path", "", "path to migrations")
	flag.StringVar(&migrationTable, "migration-table", "migrations", "name of migrations table")
	flag.Parse()

	if dbUser == "" {
		panic("db-user is required")
	}
	if dbName == "" {
		panic("db-name is required")
	}
	if migrationPath == "" {
		panic("migration-path is required")
	}

	dsn := fmt.Sprintf("mysql://%s:%s@tcp(%s:%s)/%s?x-migrations-table=%s",
		dbUser,
		dbPassword,
		dbHost,
		dbPort,
		dbName,
		migrationTable,
	)

	m, err := migrate.New(
		"file://"+migrationPath,
		dsn,
	)
	if err != nil {
		panic(err)
	}

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			fmt.Println("no migrations to apply")
			return
		}
		panic(err)
	}

	fmt.Println("migrations applied")
}
