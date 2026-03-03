package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	"github.com/rc-cristian/bia-consumption-service/internal/handler"
	"github.com/rc-cristian/bia-consumption-service/internal/repository"
	"github.com/rc-cristian/bia-consumption-service/internal/usecase"
)

func main() {

	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("No .env file found")
	}

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")

	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost,
		dbPort,
		dbUser,
		dbPassword,
		dbName,
	)

	db, err := sql.Open("postgres", connStr)

	if err != nil {
		log.Fatal("Error connecting to database:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("Database not reachable:", err)
	}

	log.Println("✅ Connected to PostgreSQL successfully")

	repo := repository.NewPostgresConsumptionRepository(db)
	service := usecase.NewConsumptionService(repo)
	consumptionHandler := handler.NewConsumptionHandler(service)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Service is running 🚀"))
	})

	http.HandleFunc("/consumption", consumptionHandler.GetConsumption)

	server := &http.Server{
		Addr:    ":8080",
		Handler: nil,
	}
	log.Println("🚀 Server running on port 8080")
	log.Fatal(server.ListenAndServe())
}
