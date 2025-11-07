package db

import (
	"fmt"

	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

func Open(connStr string) (*gorm.DB, error) {
	// connStr bisa ODBC-style (server=...;Trusted_Connection=yes;...)
	// atau URL-style (sqlserver://...)
	gdb, err := gorm.Open(sqlserver.New(sqlserver.Config{
		DSN: connStr,
	}), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("gorm.Open: %w", err)
	}

	sqlDB, err := gdb.DB()
	if err != nil {
		return nil, fmt.Errorf("get sql.DB: %w", err)
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("db.Ping: %w", err)
	}
	return gdb, nil
}
