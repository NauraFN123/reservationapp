package handlers

import (
    "database/sql"
    "fmt"
    "net/http"
    "time"
	"encoding/json"
	"reservationapp/models"
	"reservationapp/repository"

)


func HandleGetAvailability(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
       
        dateStr := r.URL.Query().Get("date")
        if dateStr == "" {
            http.Error(w, "Query parameter 'date' wajib diisi", http.StatusBadRequest)
            return
        }

        _, err := time.Parse("2006-01-02", dateStr)
        if err != nil {
            http.Error(w, "Format tanggal tidak valid. Gunakan YYYY-MM-DD", http.StatusBadRequest)
            return
        }

        
        allTimeslots, err := repository.GetAllTimeslots(db)
        if err != nil { 
			http.Error(w, "Gagal mengambil timeslots", http.StatusInternalServerError)
		 }

        allCourts, err := repository.GetAllCourts(db)
        if err != nil { 
			http.Error(w, "Gagal mengambil courts", http.StatusInternalServerError)
		 }

        
		occupiedSlots, err := repository.GetOccupiedSlots(db, dateStr)
        if err != nil { 
			http.Error(w, "Gagal mengambil occupied slots", http.StatusInternalServerError)
		}

       
        occupiedMap := make(map[string]bool)
        for _, res := range occupiedSlots {
            key := fmt.Sprintf("%d-%d", res.CourtID, res.TimeslotID)
            occupiedMap[key] = true
        }

        
        var result []models.AvailableCourtSlot

        for _, timeslot := range allTimeslots {
            availableCourts := []models.Court{}
            
            for _, court := range allCourts {
                key := fmt.Sprintf("%d-%d", court.ID, timeslot.ID)
                
                if _, isOccupied := occupiedMap[key]; !isOccupied {

                    availableCourts = append(availableCourts, court)
                }
            }


            if len(availableCourts) > 0 {
                result = append(result, models.AvailableCourtSlot{
                    TimeslotID: timeslot.ID,
                    StartTime:  timeslot.StartTime,
                    EndTime:    timeslot.EndTime,
                    AvailableCourts: availableCourts,
                })
            }
        }

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(result)
    }
}