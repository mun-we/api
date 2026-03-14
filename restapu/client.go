package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

//client :=&http.Client
func main () {
	//creating a http client
	client := &http.Client{}
	//creating a new request
	req ,err :=http.NewRequest("GET","dog.ceo/api/breeds/image/random",nil)
	//req,err :=http.Newrequest ("methid","url","body")
	 if err !=nil {
		log.Fatal(err)
		return
	 }
	 // sending reuest
	 resp,err := client.Do(req)
	 if err != nil {
		log.Println("error handling requests:",err)
		return
	 }
	 defer resp.Body.Close()
	 //read rensponse body
	 body,err := io.ReadAllclient := &http.Client{}(resp.Body)
	 if err != nil {
		log.Println("error reading rensponse:",err)
		return
	 }
	 fmt.Println(string(body))
	
}
//create a http client
//create  a request
// receive the read rensponse
//read the rensponse body
//byte strings
//process body