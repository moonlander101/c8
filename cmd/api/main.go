package main

import (
	"c8/modules/chat/app"
	"net/http"
)

func main() {
	println("Starting server")
	err := http.ListenAndServe(":8080", app.BuildHandler())
	println("Server Stopped: ", err)
}
