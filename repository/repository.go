package repository
import (
	"database/sql"
	"reservationapp/models"
)

func GetAllCourts(db *sql.DB) ([]models.Court, error) {
	query := "SELECT id, name, description FROM courts"
	
	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var courts []models.Court
	for rows.Next() {
		var c models.Court
		if err := rows.Scan(&c.ID, &c.Name, &c.Description); err != nil {
			return nil, err
		}
		courts = append(courts, c)
	}
	return courts, nil
}

func GetAllTimeslots(db *sql.DB) ([]models.Timeslot, error) {
	query := "SELECT id, start_time, end_time FROM timeslots"

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var timeslots []models.Timeslot
	for rows.Next() {
		var t models.Timeslot
		if err := rows.Scan(&t.ID, &t.StartTime, &t.EndTime); err != nil {
			return nil, err
		}
		timeslots = append(timeslots, t)
	}
	return timeslots, nil
}

func GetOccupiedSlots(db *sql.DB, reservationDate string) ([]models.Reservation, error) {
	query := `
		SELECT court_id, timeslot_id
		FROM reservations
		WHERE reservation_date = ?`
	rows, err := db.Query(query, reservationDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reservations []models.Reservation
	for rows.Next() {
		var r models.Reservation
		if err := rows.Scan(&r.CourtID, &r.TimeslotID); err != nil {
			return nil, err
		}
		reservations = append(reservations, r)
	}
	return reservations, nil
}

func InsertReservation(db *sql.DB, data models.NewReservationData) (int64, error) {
	query := `
		INSERT INTO reservations` + `
		(court_id, timeslot_id, reservation_date, customer_name, customer_phone, customer_email, status)
		VALUES (?, ?, ?, ?, ?, ?, 'Pending Payment')`
	
	result, err := db.Exec(query, data.CourtID, data.TimeslotID, data.ReservationDate, data.CustomerName, data.CustomerPhone, data.CustomerEmail)
	if err != nil {
		return 0, err
	}

	return result.LastInsertId()
}

func CheckSingleAvailability(db *sql.DB, courtID, timeslotID int, reservationDate string) (bool, error) {
	query := `
		SELECT COUNT(*) 
		FROM reservations 
		WHERE court_id = ? AND timeslot_id = ? AND reservation_date = ? AND status IN ('Pending Payment', 'Confirmed')`
	var count int
	err := db.QueryRow(query, courtID, timeslotID, reservationDate).Scan(&count)
	if err != nil {
		return false, err
	}
	return count == 0, nil
}

func UpdateReservationStatus(db *sql.DB, reservationID int, newStatus string) error {
	query := `
		UPDATE reservations
		SET status = ?` + `
		WHERE id = ?`
	_, err := db.Exec(query, newStatus, reservationID)
	return err
}