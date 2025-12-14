package main

import (
	"encoding/json"
	"fmt"

	"sso/internal/shared/clock"
	"sso/internal/shared/response"
)

func main() {
	clock := clock.NewRealClock()
	
	// Test error response with details
	resp := response.NewErrorWithDetails[interface{}](clock, 500, "test", "This is a detailed error message", "User-friendly message")
	
	jsonData, err := json.Marshal(resp)
	if err != nil {
		fmt.Printf("Error marshaling: %v\n", err)
		return
	}
	
	fmt.Printf("Response JSON: %s\n", string(jsonData))
	
	// Check if error field is present
	var result map[string]interface{}
	json.Unmarshal(jsonData, &result)
	
	if errorField, ok := result["error"]; ok {
		fmt.Printf("✓ Error field found: %s\n", errorField)
	} else {
		fmt.Println("✗ Error field NOT found in response")
		fmt.Printf("Available fields: %v\n", result)
	}
}

