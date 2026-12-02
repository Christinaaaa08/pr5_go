package main

import (
	"log"

	"incident-tracker/internal/database"
	"incident-tracker/internal/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	db, err := database.Connect()
	if err != nil {
		log.Fatalf("[DB] Не вдалося підключитися до PostgreSQL: %v", err)
	}
	log.Println("[DB] Підключення до PostgreSQL успішне, міграцію виконано")

	r := gin.Default()
	v1 := r.Group("/api/v1")
	handler.NewIncidentHandler(db).Register(v1)

	log.Println("[СЕРВЕР] Incident Tracker API запущено на порту :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
