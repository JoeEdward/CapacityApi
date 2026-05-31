package main

import (
	app "CapacityApp/transport"
	mw "CapacityApp/transport/middleware"
	"fmt"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
)

func main() {

	server := app.MakeServer()
	server.Router.Use(mw.ApiAuthMiddleware(server))
	server.MountHandlers()
	fmt.Println(fmt.Sprintf("server running on port: %s", server.Port))
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%s", server.Port), server.Router))
}
