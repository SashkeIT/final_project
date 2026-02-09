package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("TODO_PORT")
	if port == "" {
		port = "7540"
	}

	http.Handle("/", http.FileServer(http.Dir("./web")))

	fmt.Printf("server is running on %s\n", port)
	http.ListenAndServe(":"+port, nil)
}
