package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	// Test registration endpoint
	registerURL := "http://localhost:8080/api/v1/auth/register"
	
	registerData := map[string]interface{}{
		"mobile_number":          "09999999999",
		"national_identity_code": "9876543210",
		"password":               "Test1234!",
		"birth_date":             "1990-01-15",
		"first_name":             "تست",
		"last_name":              "کاربر",
		"email":                  "newtest@example.com",
	}
	
	jsonData, err := json.Marshal(registerData)
	if err != nil {
		fmt.Printf("Error marshaling JSON: %v\n", err)
		return
	}
	
	fmt.Println("Testing registration endpoint...")
	fmt.Printf("URL: %s\n", registerURL)
	fmt.Printf("Request: %s\n", string(jsonData))
	fmt.Println()
	
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	
	req, err := http.NewRequest("POST", registerURL, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		return
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("Error making request: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		return
	}
	
	fmt.Printf("Status Code: %d\n", resp.StatusCode)
	fmt.Printf("Response: %s\n", string(body))
	
	var responseData map[string]interface{}
	if err := json.Unmarshal(body, &responseData); err == nil {
		if errorMsg, ok := responseData["error"].(string); ok {
			fmt.Printf("\n=== ERROR DETAILS ===\n%s\n", errorMsg)
		}
	}
}

