package graydex

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Config struct {
	db      *sql.DB
	addr    string
	port    string
	lookup  bool
	verbose bool
}

var config Config

func Start(db *sql.DB, addr, port string, lookup, verbose bool) {
	config.db = db
	config.addr = addr
	config.port = port
	config.lookup = lookup
	config.verbose = verbose

	// Check sqlite file for existing table
	// CheckTableExists(db)

	// Create the database table
	CreateTable(db)

	newComic := comic{
		gcd_id:    45,
		barcode:   398198129818,
		slabbed:   1,
		grade:     "9.8",
		supplier:  "ebay",
		cost:      600.00,
		purchased: time.Now(),
		tags:      "[meow, woof]",
		notes:     "Something",
	}
	AddComic(db, newComic)

	newComicTwo := comic{
		gcd_id:    34,
		barcode:   238198129818,
		slabbed:   0,
		grade:     "VF",
		supplier:  "midtown",
		cost:      5.00,
		purchased: time.Now(),
		tags:      "[darth, woof]",
		notes:     "Something else",
	}
	AddComic(db, newComicTwo)

	result := QueryByBarcode(db, "QueryByBarcode")
	for _, aComic := range result {
		fmt.Printf("[*] Queried: %s\n", aComic.gcd_id)
	}
}
