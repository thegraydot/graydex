package main

import (
	"database/sql"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strconv"

	"github.com/TheGrayDot/graydex/internal/graydex"
)

var Version = "dev"
var Hash = "mode"

func main() {
	fmt.Printf("[*] graydex %s-%s\n", Version, Hash)

	// Configure command line arguments
	file := flag.String("f", "comics.db", "File name of the SQLite DB")
	addr := flag.String("a", "127.0.0.1", "Address of graypi server")
	port := flag.String("p", "9999", "Port of graypi server")
	lookup := flag.Bool("l", false, "Lookup barcode/GCD ID using graypi")
	verbose := flag.Bool("v", false, "Prints verbose information")
	flag.Parse()

	// Check for database file
	// _, err := os.Stat(*file)
	// if os.IsNotExist(err) {
	// 	fmt.Printf("[*] Error: File doesn't exist: %s\n", *file)
	// 	os.Exit(1)
	// }

	// Create SQLite database file
	// file, err := os.Create("comics.db")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// file.Close()

	// Connect to database
	database, err := sql.Open("sqlite3", *file)
	if err != nil {
		fmt.Printf("[*] Error: Cannot open SQLite file %s\n", *file)
		os.Exit(1)
	}
	// // defer close
	// defer db.Close()

	// If using graypi lookup, check provided properties
	if *lookup {
		// Check provided IP address
		if !validateAddr(*addr) {
			fmt.Printf("[*] Error: Invalid IP address %s\n", *addr)
			os.Exit(1)
		}
		// Check provided port
		if !validatePort(*port) {
			fmt.Printf("[*] Error: Invalid port %s\n", *port)
			os.Exit(1)
		}
		// TODO: Check connection to server
	}

	graydex.Start(database, *addr, *port, *lookup, *verbose)
}

func validateAddr(addr string) bool {
	re, _ := regexp.Compile(`^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$`)
	if re.MatchString(addr) {
		return true
	}
	return false
}

func validatePort(port string) bool {
	portInt, err := strconv.ParseInt(port, 10, 0)
	if err != nil {
		return false
	}
	if portInt >= 0 && portInt <= 65535 {
		return true
	}
	return false
}
