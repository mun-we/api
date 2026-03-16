package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Item struct {
	Id    int    `json:"Id"`
	Name  string `json:"Name"`
	Price int    `json:"price"`
}

var items []Item

func itemshandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		
		w.Header().Set("content-type", "application/json")
		//unmarrshalling json
		json.NewEncoder(w).Encode(items)
	} else if r.Method == http.MethodPost {
		w.Header().Set("content-type", "application/json")
		var newitem Item
		// mashaling json
		err := json.NewDecoder(r.Body).Decode(&newitem)
		if err != nil {
			http.Error(w, "invalid file", http.StatusBadRequest)
			return
		}
		newitem.Id = len(items) + 1
		items = append(items, newitem)
	} else {
		http.Error(w, "that metod is not allowed", http.StatusMethodNotAllowed)
	}
}
func main() {
	http.HandleFunc("/items", itemshandler)
	fmt.Println("server runing at port :8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}

}
