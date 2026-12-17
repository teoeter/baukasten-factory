// Command todo serves the to-do list over HTTP.
package main

import (
	"flag"
	"log"
	"net/http"

	"app"
)

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	flag.Parse()
	log.Printf("listening on %s", *addr)
	log.Fatal(http.ListenAndServe(*addr, app.NewHandler(app.NewList())))
}
