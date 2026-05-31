package main

import (
	app "CapacityApp/transport"
	"fmt"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

func main() {

	server := app.MakeServer()
	server.MountHandlers()
	fmt.Println(fmt.Sprintf("server running on port: %s", server.Port))
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", server.Port), server.Router))
}
