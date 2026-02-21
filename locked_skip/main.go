package main

import (
	"exclusiveLocks/airline"
	"sync"

	log "github.com/sirupsen/logrus"
)

func book(user *airline.User) (*airline.Seat, error) {

	txn, _ := airline.DB.Begin()

	row := txn.QueryRow(`SELECT id, name, trip_id, user_id from seats
	where trip_id = 1 and user_id IS NULL
	ORDER BY id LIMIT 1 FOR UPDATE SKIP LOCKED`)
	if row.Err() != nil {
		return nil, row.Err()
	}
	var seat airline.Seat
	row.Scan(&seat.ID, &seat.Name, &seat.TripId, &seat.UserId)

	_, err := txn.Exec("UPDATE seats set user_id = ? where id = ?", user.ID, seat.ID)
	if err != nil {
		return nil, err
	}

	err = txn.Commit()
	if err != nil {
		return nil, err
	}
	return &seat, nil
}

func main() {
	airline.ResetSeats()
	list_users, _ := airline.Users()
	var wg sync.WaitGroup
	wg.Add(len(list_users))
	for ix := range list_users {
		go func(user *airline.User) {
			seat, err := book(user)
			if err != nil {
				log.Error("Can't assign", err)
			} else {
				log.Infof("%s assgined to %s", user.Name, seat.Name)
			}
			wg.Done()
		}(&list_users[ix])
	}

	wg.Wait()
	airline.PrintSeats()
}
