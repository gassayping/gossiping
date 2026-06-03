package main

import (
	"log"
	"net/http"

	"gossiping/handler"
)

const ADDR = ":8888"

func main() {
	h := handler.NewHandler()
	http.HandleFunc("GET /{file...}", h.HandleFunc)
	log.Fatal(http.ListenAndServe(ADDR, nil))
}
