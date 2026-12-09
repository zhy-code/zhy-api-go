package poetry

import (
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"

	"zhy-api/internal/config"
)

func TestDSNRequiresTarget(t *testing.T) {
	_, err := DSN(config.MySQL{User: "app", Database: "poetry"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDSNTCP(t *testing.T) {
	raw, err := DSN(config.MySQL{
		User:     "app",
		Password: "p@ss:word",
		Host:     "127.0.0.1",
		Database: "poetry",
	})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := mysql.ParseDSN(raw)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Addr != "127.0.0.1:3306" || parsed.DBName != "poetry" || parsed.Passwd != "p@ss:word" {
		t.Fatalf("parsed = %+v", parsed)
	}
	if parsed.Collation != "utf8mb4_general_ci" || !parsed.ParseTime || parsed.Loc.String() != "Asia/Shanghai" {
		t.Fatalf("session = collation %s parseTime %v loc %v", parsed.Collation, parsed.ParseTime, parsed.Loc)
	}
}

func TestDSNSocket(t *testing.T) {
	raw, err := DSN(config.MySQL{
		User:     "app",
		Database: "poetry",
		Host:     "ignored.example",
		Socket:   "/tmp/mysql.sock",
	})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := mysql.ParseDSN(raw)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Net != "unix" || parsed.Addr != "/tmp/mysql.sock" {
		t.Fatalf("parsed net=%s addr=%s", parsed.Net, parsed.Addr)
	}
}

func TestWordQueryHidesDeletedRows(t *testing.T) {
	if !strings.Contains(wordByNameSQL, "deleted_at IS NULL") {
		t.Fatal(wordByNameSQL)
	}
	if !strings.Contains(wordByNameSQL, "feng_shi_number") || !strings.Contains(wordByNameSQL, "hong_en_number") {
		t.Fatal(wordByNameSQL)
	}
}
