package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

func userhandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		resp, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "erro uploading dos", http.StatusInternalServerError)
			return
		}
		defer r.Body.Close()
		var user User
		err = json.Unmarshal(resp, &user)
		if err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
		}
		fmt.Fprintln(w, "details accessed succesfully", http.StatusAccepted)
		fmt.Println("user", user.Name)
		fmt.Println("email", user.Email)
		fmt.Println("age", user.Age)

	} else if r.Method == http.MethodGet {
		u := User{Name: "maxwell", Email: "max@example.com", Age: 34}
		err, post := json.Marshal(u)
		if err != nil {
			http.Error(w, "erro accessing user", http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, post)
	}
}
func main() {
	http.HandlerFunc("/user",userhandler)

	fmt.Println("server running at port :8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}

}
