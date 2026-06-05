package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"telemetry-engine/internal/controller/http_adapter"
	"telemetry-engine/internal/repository/telemetry"
	"telemetry-engine/internal/usecase/createtelemetry"

	"github.com/jmoiron/sqlx"
)

func main() {
	db_user := os.Getenv("POSTGRES_USER")
	db_password := os.Getenv("POSTGRES_PASSWORD")
	db_host := os.Getenv("DB_HOST")
	db_name := os.Getenv("POSTGRES_DB")
	db_port := 5432

	db_url := fmt.Sprintf("postgres://%s:%s@%s:%d/%s", db_user, db_password, db_host, db_port, db_name)

	db, err := sqlx.Connect("pgx", db_url)
	if err != nil {
		log.Fatalln(err.Error())
	}
	defer db.Close()

	telemetryRepo := telemetry.New(db)
	telemetryUseCase := createtelemetry.NewUseCase(telemetryRepo)
	telemetryHandler := http_adapter.NewTelemetryHandler(telemetryUseCase)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/telemetry", telemetryHandler.CreateTelemetryHandler)

	log.Println("Starting server on port 8080")
	log.Fatal(http.ListenAndServe(":8080", mux))

}