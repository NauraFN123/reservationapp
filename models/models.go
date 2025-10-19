package models

import "time"


type Court struct {
    ID          int    `json:"id" db:"id"`
    Name        string `json:"name" db:"name"`
    Description string `json:"description" db:"description"`
}


type Timeslot struct {
    ID         int    `json:"id" db:"id"`
    StartTime  string `json:"start_time" db:"start_time"` // Gunakan string untuk kemudahan JSON
    EndTime    string `json:"end_time" db:"end_time"`     // Gunakan string untuk kemudahan JSON
}


type Reservation struct {
    CourtID     int `db:"court_id"`
    TimeslotID  int `db:"timeslot_id"`
}


type NewReservationData struct {
    CourtID         int       `json:"court_id"`
    TimeslotID      int       `json:"timeslot_id"`
    ReservationDate time.Time `json:"reservation_date"`
    CustomerName    string    `json:"customer_name"`
    CustomerPhone   string    `json:"customer_phone"`
    CustomerEmail   string    `json:"customer_email"`
}


type AvailableCourtSlot struct {
    TimeslotID   int    `json:"timeslot_id"`
    StartTime    string `json:"start_time"`
    EndTime      string `json:"end_time"`
    AvailableCourts []Court `json:"available_courts"` 
}