package graydex

import (
	"database/sql"
	"fmt"
)

func CreateTable(db *sql.DB) {
	create_table := `
		CREATE TABLE IF NOT EXISTS "comics" (
			"gcd_id" INTEGER NOT NULL PRIMARY KEY,
			"barcode" INTEGER,
			"slabbed" INTEGER,
			"grade" TEXT,
			"supplier" TEXT,
			"cost" FLOAT,
			"purchased" TIMESTAMP,
			"tags" TEXT,
			"notes" TEXT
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
			gcd_id,
			barcode,
			slabbed,
			grade,
			supplier,
			cost,
			purchased,
			tags,
			notes
		)
		VALUES (
			?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	stmt.Exec(
		newComic.gcd_id,
		newComic.barcode,
		newComic.slabbed,
		newComic.grade,
		newComic.supplier,
		newComic.cost,
		newComic.purchased,
		newComic.tags,
		newComic.notes,
	)
	defer stmt.Close()
	fmt.Printf("[*] Added ID: %v Barcode: %v \n", newComic.gcd_id, newComic.barcode)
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
		err = rows.Scan(&aComic.gcd_id)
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
