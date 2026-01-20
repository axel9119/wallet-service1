package main

import (
	"log"
	"os"
	"wallet-service/internal/handler"
	"wallet-service/internal/repository"
	"wallet-service/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load("config.env"); err != nil {
		log.Println("No .env file found")
	}

	db, err := repository.NewDB()
	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewWalletRepo(db)
	svc := service.NewWalletService(repo)
	h := handler.NewWalletHandler(svc)

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	r := gin.Default()
	h.Register(r)

	log.Println("Server started on port", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}

