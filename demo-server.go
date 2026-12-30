package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ready")
	})
	log.Fatal(http.ListenAndServe("127.0.0.1:3000", nil))
}
