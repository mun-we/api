package main

import (
	"encoding/json"
	"fmt"
	"log"
)

//convarting go data structures into json representation
type Person struct {
	Name string `json:"name"`
	Age int `json:"age"`
}
func main () {
	p := Person{Name: "alice", Age: 30}
	jsomdata,err := json.Marshal(p)
	 if err!= nil {
		log.Println(err)
	 }
	fmt.Println(string(jsomdata))


}
