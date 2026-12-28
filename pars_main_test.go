package main

import (
	Ozon "Parsik/Sites/Ozon"
	"database/sql"
	"errors"
	"testing"
)

func TestProductHistory(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec("CREATE TABLE users(email TEXT,products TEXT);INSERT INTO users VALUES ('user','[]')"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"book", "pen"} {
		if err := saveProduct(db, "user", Ozon.Product{Name: name}); err != nil {
			t.Fatal(err)
		}
	}
	var count int
	if err := db.QueryRow("SELECT json_array_length(products) FROM users").Scan(&count); err != nil || count != 2 {
		t.Fatal(count, err)
	}
	if !errors.Is(saveProduct(db, "missing", Ozon.Product{}), sql.ErrNoRows) {
		t.Fatal("missing user")
	}
}
