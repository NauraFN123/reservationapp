// File: main.go

package main

import (
    "database/sql"
    "fmt"
    "log"
    "net/http"
    
    // Import router (kita pakai gorilla/mux yang umum)
    "github.com/gorilla/mux"
    // Import CORS (wajib karena frontend di port 3000)
    "github.com/rs/cors"
    
    // Import handlers dan repository Anda
    "reservationapp/handlers"
    // Anda mungkin perlu menginstal driver MySQL: go get github.com/go-sql-driver/mysql
    _ "github.com/go-sql-driver/mysql" 
)

const port = ":8080"

func main() {

    db, err := sql.Open("mysql", "root:@tcp(127.0.0.1:3307)/reservation_app")
    if err != nil {
        log.Fatalf("Error opening database: %v", err)
    }
    defer db.Close()

    err = db.Ping()
    if err != nil {
        log.Fatalf("Error connecting to database: %v", err)
    }
    fmt.Println("Database connection established.")

    router := mux.NewRouter()
    router.HandleFunc("/api/v1/availability", handlers.HandleGetAvailability(db)).Methods("GET", "OPTIONS")
    router.HandleFunc("/api/v1/reservation", handlers.HandleCreateReservation(db)).Methods("POST", "OPTIONS")
    router.HandleFunc("/api/v1/reservation/confirm/{id}", handlers.HandleConfirmReservation(db)).Methods("POST", "OPTIONS")


    c := cors.New(cors.Options{
        AllowedOrigins:   []string{"http://localhost:3000"}, // Izinkan frontend NextJS
        AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
        AllowedHeaders:   []string{"Content-Type"},
        AllowCredentials: true,
        Debug:            true, 
    })

    handler := c.Handler(router)

    fmt.Printf("Server started on port %s\n", port)
    log.Fatal(http.ListenAndServe(port, handler))
}