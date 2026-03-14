package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)
func main () {
	client := &http.Client{}
	data := map[string]string{"name":"mary","age":"30","email":"mary123@example.com"}

	jsondata,_ := json.Marshal(data)
//send new request
	req,err := http.NewRequest("POST","https://api.example.com/users",bytes.NewBuffer(jsondata))
	req.Header.Set("contnt-type","application/json")//set request header
	if err != nil {
		log.Println("erro creating request",err)
		return
	}
	//send request
	resp,err := client.Do(req)
	if err != nil {
		log.Println("error sending request ",err)
		return
	}
	defer resp.Body.Close()
	body,err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("error reading rensponse ",err)
		return
	}
	fmt.Println(string(body))
	
}
