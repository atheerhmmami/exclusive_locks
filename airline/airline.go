package airline

import (
	"fmt"

	log "github.com/sirupsen/logrus"
)

type Seat struct {
	ID     int
	Name   string
	TripId int
	UserId *int // pointer so it can be NULL
}

type Trip struct {
	ID   int
	Name string
}

type User struct {
	ID   int
	Name string
}

func Users() ([]User, error) {
	rows, err := DB.Query(`SELECT id, name FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name); err != nil {
			return nil, err
		}
		users = append(users, u)
	}

	return users, rows.Err()
}
func ResetSeats() error {
	_, err := DB.Exec(`UPDATE seats SET user_id = NULL`)
	return err
}
func PrintSeats() error {
	var occupied int
	err := DB.QueryRow(`SELECT COUNT(*) FROM seats WHERE user_id IS NOT NULL`).Scan(&occupied)
	if err != nil {
		return err
	}

	rows, err := DB.Query(`SELECT seats.name, users.name FROM seats 
		JOIN users ON seats.user_id = users.id
		WHERE seats.user_id IS NOT NULL`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var seatName, userName string
		if err := rows.Scan(&seatName, &userName); err != nil {
			return err
		}
		log.Printf("%s was assigned the seat %s\n", userName, seatName)
	}

	total := 100
	for i := 0; i < total; i++ {
		if i < occupied {
			fmt.Print("x ")
		} else {
			fmt.Print(". ")
		}
		if (i+1)%20 == 0 {
			fmt.Println()
		}
	}

	return rows.Err()
}
