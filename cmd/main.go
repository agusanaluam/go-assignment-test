package main

import (
	"fmt"

	"go-assignment-test/internal/config"
	"go-assignment-test/internal/router"
)

// @title Swagger Product API
// @version 1.0
// @description This is a API Documentation Product.
// @termsOfService http://swagger.io/terms/

// @schemes https http
// @BasePath /api
func main() {
	app := config.Application{}
	err := app.Init()
	if err != nil {
	ReInitialize:
		err := app.Init()
		if err != nil {
			goto ReInitialize
		}

	}

	port := app.API.Port
	fmt.Printf("Starting Auth-Service at %s:%s\n", "http://localhost", port)
	r := router.SetupApi(&app)
	r.Run(fmt.Sprintf(":%v", port))

}
