package poetry

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"time"

	"github.com/go-sql-driver/mysql"

	"zhy-api/internal/config"
)

// Open opens the poetry MySQL database. It does not create or alter tables.
func Open(ctx context.Context, db config.MySQL) (*sql.DB, error) {
	dsn, err := DSN(db)
	if err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(10)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return sqlDB, nil
}

// DSN builds a go-sql-driver DSN. Collation matches the PHP poetry connection.
func DSN(db config.MySQL) (string, error) {
	if !db.Enabled() {
		return "", fmt.Errorf("mysql database is not configured")
	}
	cfg := mysql.Config{
		User:                 db.User,
		Passwd:               db.Password,
		DBName:               db.Database,
		ParseTime:            true,
		Loc:                  shanghai(),
		Collation:            "utf8mb4_general_ci",
		AllowNativePasswords: true,
	}
	if db.Socket != "" {
		cfg.Net = "unix"
		cfg.Addr = db.Socket
	} else {
		port := db.Port
		if port == "" {
			port = "3306"
		}
		cfg.Net = "tcp"
		cfg.Addr = net.JoinHostPort(db.Host, port)
	}
	return cfg.FormatDSN(), nil
}

// shanghai matches config/app.php timezone PRC, so DATETIME values format like Laravel.
func shanghai() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("PRC", 8*60*60)
	}
	return loc
}
