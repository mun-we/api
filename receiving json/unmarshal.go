package main

import (
	"encoding/json"
	"fmt"
	"log"
)

//converting json data into go format
//unmashling
// err := json.Unmarsal(json data,&destination value)
type Student struct {
	Name string`json:"name"`
	Age  int `json:"age"`
}
func main () {
	jsondata := []byte (`{"name":"Alie","age":30}`)
	var p Student // destination
	err := json.Unmarshal(jsondata,&p)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(p)
}
