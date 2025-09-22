package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
)

func apiCall(url string) string {
	loadEnv()
	apiToken := os.Getenv("API_TOKEN")
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Print(err.Error())
	}
	req.Header.Add("Authorization", "Bearer "+apiToken)
	req.Header.Add("accept", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Print(err.Error())
	}
	defer res.Body.Close()

	fmt.Println("Response status:", res.Status)
	data, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Print(err.Error())
	}
	return string(data)
}
