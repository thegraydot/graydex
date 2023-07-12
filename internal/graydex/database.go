package graydex

import (
	"database/sql"
	"fmt"
)

func CreateTable(db *sql.DB) {
	create_table := `
		CREATE TABLE IF NOT EXISTS "comics" (
			"id" INTEGER NOT NULL PRIMARY KEY AUTOINCREMENT,
			"gcd_id" INTEGER NOT NULL,
			"barcode" INTEGER,
			"title" TEXT,
			"year" TEXT,
			"issue" TEXT,
			"slabbed" INTEGER,
			"grade" TEXT,
			"supplier" TEXT,
			"cost" FLOAT,
			"purchased" TIMESTAMP,
			"tags" TEXT
		);`
	query, err := db.Prepare(create_table)
	if err != nil {
		fmt.Println(err)
	}
	query.Exec()
	fmt.Println("[*] Created 'comics' table")
}

func AddComic(db *sql.DB, newComic comic) {
	stmt, _ := db.Prepare(`
	    INSERT INTO comics (
			id,
			gcd_id,
			barcode,
			title,
			year,
			issue,
			slabbed,
			grade,
			supplier,
			cost,
			purchased,
			tags
		)
		VALUES (
			?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	stmt.Exec(
		nil,
		newComic.gcd_id,
		newComic.barcode,
		newComic.title,
		newComic.year,
		newComic.issue,
		newComic.slabbed,
		newComic.grade,
		newComic.supplier,
		newComic.cost,
		newComic.purchased,
		newComic.tags)
	defer stmt.Close()
	fmt.Printf("[*] Added ID: %v Barcode: %v \n", newComic.id, newComic.barcode)
}

func QueryByBarcode(db *sql.DB, barcode string) []comic {
	rows, err := db.Query(`
	    SELECT title 
		FROM comics 
		WHERE barcode = barcode
	`)

	defer rows.Close()

	err = rows.Err()
	if err != nil {
		fmt.Printf("[*] %s\n", err)
	}

	comics := make([]comic, 0)

	for rows.Next() {
		aComic := comic{}
		err = rows.Scan(&aComic.title)
		if err != nil {
			fmt.Printf("[*] %s\n", err)
		}
		comics = append(comics, aComic)
	}

	err = rows.Err()
	if err != nil {
		fmt.Printf("[*] %s\n", err)
	}

	return comics
}
