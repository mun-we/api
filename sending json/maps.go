package main
//converting go data structures into json format

import (
	"encoding/json"
	"fmt"
)

func main() {
	mymap := map[string]int{"apple": 1, "banana": 2}
	mapdata, _ := json.Marshal(mymap)
	fmt.Println(string(mapdata))

	numbere := []int{1, 2, 3, 4, 5}
	num, _ := json.Marshal(numbere)
	fmt.Println(string(num))
}
