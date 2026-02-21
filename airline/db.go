package airline

import (
	"database/sql"
	"log"

	_ "github.com/go-sql-driver/mysql"
)

var DB *sql.DB

func init() {
	var err error
	DB, err = sql.Open("mysql", "root:airline@tcp(localhost:3306)/Airline")
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatalf("failed to connect to db: %v", err)
	}

	// if err = migrate(); err != nil {
	// 	log.Fatalf("failed to migrate: %v", err)
	// }
}

func migrate() error {
	_, err := DB.Exec(`
		CREATE TABLE IF NOT EXISTS trips (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(255) NOT NULL
		);

		CREATE TABLE IF NOT EXISTS users (
			id INT AUTO_INCREMENT PRIMARY KEY,
			name VARCHAR(255) NOT NULL
		);

		CREATE TABLE IF NOT EXISTS seats (
			id      INT AUTO_INCREMENT PRIMARY KEY,
			name    VARCHAR(255) NOT NULL,
			trip_id INT NOT NULL,
			user_id INT NULL,
			FOREIGN KEY (trip_id) REFERENCES trips(id)
		);
	`)
	return err
}
