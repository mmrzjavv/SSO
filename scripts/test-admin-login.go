package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func main() {
	apiBaseURL := os.Getenv("API_BASE_URL")
	if apiBaseURL == "" {
		apiBaseURL = "http://localhost:8080"
	}

	loginURL := apiBaseURL + "/api/v1/auth/login"

	// Test login request with new admin user
	loginData := map[string]string{
		"email":    "admin@admin.com",
		"password": "12345",
	}

	jsonData, err := json.Marshal(loginData)
	if err != nil {
		fmt.Printf("❌ Failed to marshal JSON: %v\n", err)
		return
	}

	fmt.Printf("🔍 Testing login with new admin user...\n")
	fmt.Printf("   URL: %s\n", loginURL)
	fmt.Printf("   Email: %s\n", loginData["email"])
	fmt.Printf("   Password: %s\n", loginData["password"])
	fmt.Println()

	// Make request
	resp, err := http.Post(loginURL, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("❌ Failed to make request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("❌ Failed to read response: %v\n", err)
		return
	}

	// Print response
	fmt.Printf("📥 Response:\n")
	fmt.Printf("   Status Code: %d\n", resp.StatusCode)
	fmt.Printf("   Status: %s\n", resp.Status)
	fmt.Println()
	fmt.Printf("📄 Response Body:\n")

	// Try to pretty print JSON
	var prettyJSON bytes.Buffer
	if err := json.Indent(&prettyJSON, body, "", "  "); err == nil {
		fmt.Println(prettyJSON.String())
	} else {
		fmt.Println(string(body))
	}

	if resp.StatusCode == 200 {
		fmt.Println("\n✅ Login successful!")
	} else {
		fmt.Printf("\n❌ Login failed with status %d\n", resp.StatusCode)
	}
}
