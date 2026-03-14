package main

import (
	"encoding/json"
	"fmt"
	"log"
)

//using maps and slices
 func main () {
	data := [] byte ( `{"apple":1,"banana":2} `)
	num := [] byte (`[1,2,3,4,5] `)
	var mymap map[string]int
	err := json.Unmarshal(data,&mymap)
	var numbers []int
	err = json.Unmarshal(num,&numbers)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(mymap)
	fmt.Println(numbers)
 }
