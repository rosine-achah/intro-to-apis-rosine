// package main

// import (
// 	"bytes"
// 	"encoding/json"
// 	"fmt"
// 	"io"
// 	"log"
// 	"net/http"
// 	"os"

// 	"github.com/joho/godotenv"
// )

// type ReqBody struct {
// 	Amount      string `json:"amount"`
// 	Description string `json:"description"`
// 	From        string `json:"from"`
// }

// func main() {
// 	_, err := os.Stat(".env")
// 	if err != nil {
// 		os.Exit(1)
// 	}
// 	err = godotenv.Load()
// 	if err != nil {
// 		os.Exit(1)
// 	}

// 	apiKey := os.Getenv("API_KEY")
// 	// name := os.Getenv("NAME")

// 	// phone := ""

// 	var newReqBody ReqBody

// 	fmt.Printf("phone number: ")
// 	fmt.Scanln(&newReqBody.From)

// 	fmt.Printf("amount: ")
// 	fmt.Scanln(&newReqBody.Amount)

// 	fmt.Printf("description: ")
// 	fmt.Scanln(&newReqBody.Description)

// 	fmt.Printf("phone number: ")
// if _, err := fmt.Scanln(&newReqBody.From); err != nil {
//     fmt.Println("Error reading phone number:", err)
// }

// fmt.Printf("amount: ")
// if _, err := fmt.Scanln(&newReqBody.Amount); err != nil {
//     fmt.Println("Error reading amount:", err)
// }

// fmt.Printf("description: ")
// if _, err := fmt.Scanln(&newReqBody.Description); err != nil {
//     fmt.Println("Error reading description:", err)
// }

// 	fmt.Printf("%+v\n", newReqBody)

// 	// 1. json.marshal to convert our variables into json object
// 	// 2. bytes.Newbuffer to convert the json into io.Reader

// 	reqBodyJson, err := json.Marshal(newReqBody)
// 	if err != nil {
// 		log.Fatalf("unable to marshal new req body struct: %v\n", err)
// 	}

// 	reqBody := bytes.NewBuffer(reqBodyJson)

// 	campay_collect := "https://demo.campay.net/api/collect/"
// 	req, err := http.NewRequest("POST", campay_collect, reqBody)
// 	if err != nil {
// 		log.Fatalf("unable to make new collection request: %v\n", err)
// 	}

// 	req.Header.Set("Content-Type", "application/json")
// 	req.Header.Set("Authorization", "Token "+apiKey)

// 	client := &http.Client{}
// 	resp, err := client.Do(req)
// 	if err != nil {
// 		log.Fatalf("http client cannot make collection request: %v\n", err)
// 	}

// 	fmt.Println("request status: ", resp.Status)

// 	respBytes, err := io.ReadAll(resp.Body)
// 	if err != nil {
// 		log.Fatalf("Unable to read response body: %v\n", err)
// 	}

// 	fmt.Printf("%+v", string(respBytes))
// }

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
	// Check if .env exists
	if _, err := os.Stat(".env"); err != nil {
		os.Exit(1)
	}

	// Load environment variables
	if err := godotenv.Load(); err != nil {
		os.Exit(1)
	}

	apiKey := os.Getenv("API_KEY")

	var newReqBody ReqBody

	// Read user input safely with error checking
	fmt.Printf("phone number: ")
	if _, err := fmt.Scanln(&newReqBody.From); err != nil {
		fmt.Println("Error reading phone number:", err)
	}

	fmt.Printf("amount: ")
	if _, err := fmt.Scanln(&newReqBody.Amount); err != nil {
		fmt.Println("Error reading amount:", err)
	}

	fmt.Printf("description: ")
	if _, err := fmt.Scanln(&newReqBody.Description); err != nil {
		fmt.Println("Error reading description:", err)
	}

	fmt.Printf("Input received: %+v\n", newReqBody)

	// Convert the struct to JSON
	reqBodyJson, err := json.Marshal(newReqBody)
	if err != nil {
		log.Fatalf("Unable to marshal request body: %v\n", err)
	}

	reqBody := bytes.NewBuffer(reqBodyJson)

	// Make the HTTP POST request
	campayCollectURL := "https://demo.campay.net/api/collect/"
	req, err := http.NewRequest("POST", campayCollectURL, reqBody)
	if err != nil {
		log.Fatalf("Unable to create new collection request: %v\n", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Token "+apiKey)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("HTTP client cannot make collection request: %v\n", err)
	}

	defer func() {
		if err := resp.Body.Close(); err != nil {
			fmt.Println("Error closing response body:", err)
		}
	}()

	fmt.Println("Request status:", resp.Status)

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Unable to read response body: %v\n", err)
	}

	fmt.Printf("Response body: %+v\n", string(respBytes))
}
