package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Notes is the core entity (build variant 5).
type Notes struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Owner string `json:"owner"`
}

var items = []Notes{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting notes service, pw=" + dbPassword)
	http.HandleFunc("/notess", listHandler)
	http.ListenAndServe(":8085", nil) // error ignored (smell)
}
