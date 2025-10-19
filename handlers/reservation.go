package handlers

import (
    "database/sql"
    "fmt"
    "net/http"
	"encoding/json"
	"reservationapp/models"
	"reservationapp/repository"

)


func HandleCreateReservation(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var data models.NewReservationData
        
        if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
            http.Error(w, "Input JSON tidak valid", http.StatusBadRequest)
            return
        }

        // Convert ReservationDate (time.Time) to a string in YYYY-MM-DD format expected by repository
        reservationDateStr := data.ReservationDate.Format("2006-01-02")

        isAvailable, err := repository.CheckSingleAvailability(db, data.CourtID, data.TimeslotID, reservationDateStr)
        if err != nil { 
            http.Error(w, "Gagal memeriksa ketersediaan slot", http.StatusInternalServerError)
            return
         }

        if !isAvailable {
            http.Error(w, "Slot sudah terisi. Silakan pilih slot lain.", http.StatusConflict)
            return
        }

        newReservationID, err := repository.InsertReservation(db, data)
        if err != nil { 
			http.Error(w, "Gagal membuat reservasi", http.StatusInternalServerError)
		}


        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(map[string]interface{}{
            "reservation_id": newReservationID,
            "status": "Pending Payment",
            "message": "Reservasi dibuat. Lanjut ke pembayaran.",
        })
    }
}

func HandleConfirmReservation(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
       
        reservationID := 123 

       
        
        err := repository.UpdateReservationStatus(db, reservationID, "Confirmed")
        if err != nil {
             http.Error(w, "Gagal konfirmasi reservasi atau slot sudah confirmed/cancelled.", http.StatusNotFound)
             return
        }
        

        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]string{
            "reservation_id": fmt.Sprintf("%d", reservationID),
            "status": "Confirmed",
            "message": "Pembayaran berhasil dikonfirmasi. Reservasi berhasil!",
        })
    }
}