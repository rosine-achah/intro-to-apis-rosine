package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

type ReqBody struct {
	Amount      string `json:"amount"`
	Description string `json:"description"`
	From        string `json:"from"`
}

func main() {
	_, err := os.Stat(".env")
	if err != nil {
		os.Exit(1)
	}
	err = godotenv.Load()
	if err != nil {
		os.Exit(1)
	}

	apiKey := os.Getenv("API_KEY")
	// name := os.Getenv("NAME")

	// phone := ""

	var newReqBody ReqBody

	fmt.Printf("phone number: ")
	fmt.Scanln(&newReqBody.From)

	fmt.Printf("amount: ")
	fmt.Scanln(&newReqBody.Amount)

	fmt.Printf("description: ")
	fmt.Scanln(&newReqBody.Description)

	// newReqBody.external_reference = "123"
	// newReqBody.Amount = "5"
	// newReqBody.From = "237680661612"
	// newReqBody.Description = "ghhjuyt"
	fmt.Printf("%+v\n", newReqBody)

	// 1. json.marshal to convert our variables into json object
	// 2. bytes.Newbuffer to convert the json into io.Reader

	reqBodyJson, err := json.Marshal(newReqBody)
	if err != nil {
		log.Fatalf("unable to marshal new req body struct: %v\n", err)
	}

	reqBody := bytes.NewBuffer(reqBodyJson)

	campay_collect := "https://demo.campay.net/api/collect/"
	req, err := http.NewRequest("POST", campay_collect, reqBody)
	if err != nil {
		log.Fatalf("unable to make new collection request: %v\n", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Token "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("http client cannot make collection request: %v\n", err)
	}

	fmt.Println("request status: ", resp.Status)

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Unable to read response body: %v\n", err)
	}

	fmt.Printf("%+v", string(respBytes))
}
