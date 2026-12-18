package main

import (
	"CDMS/internal/app"
	"log"
)

func main() {
	application, err := app.Init()
	if err != nil {
		log.Fatal(err)
	}

	runErr := application.Run()
	application.Close()
	if runErr != nil {
		log.Fatal(runErr)
	}
}
