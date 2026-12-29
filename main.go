package main

import (
	"errors"
	"fmt"
	"github.com/ichtrojan/go-todo/config"
	"github.com/ichtrojan/go-todo/controllers"
	"github.com/ichtrojan/go-todo/routes"
	"github.com/ichtrojan/thoth"
	"github.com/joho/godotenv"
	"log"
	"net/http"
	"os"
)

func main() {
	logger, _ := thoth.Init("log")

	if err := godotenv.Load(); err != nil {
		logger.Log(errors.New("no .env file found"))
		log.Fatal("No .env file found")
	}

	port, exist := os.LookupEnv("PORT")

	if !exist {
		logger.Log(errors.New("PORT not set in .env"))
		log.Fatal("PORT not set in .env")
	}

	database, err := config.Database()

	if err != nil {
		logger.Log(err)
		log.Fatal(err)
	}

	fmt.Println("Database Connection Successful")

	if err = controllers.Init(database); err != nil {
		logger.Log(err)
		log.Fatal(err)
	}

	err = http.ListenAndServe(":"+port, routes.Init())

	if err != nil {
		logger.Log(err)
		log.Fatal(err)
	}
}
