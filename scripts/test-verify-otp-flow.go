// Test Register + VerifyOTP flow by:
// 1. Storing OTP and registration data directly in Redis (simulating Register)
// 2. Calling VerifyOTP via HTTP
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	_ = godotenv.Load()
	redisAddr := getEnv("REDIS_ADDRESS", "127.0.0.1:16379")
	redisPass := os.Getenv("REDIS_PASSWORD")
	baseURL := getEnv("TEST_BASE_URL", "http://localhost:8080")

	// Connect to Redis
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: redisPass,
		DB:       0,
	})
	ctx := context.Background()
	if err := rdb.Ping(ctx).Err(); err != nil {
		fmt.Printf("Redis connection failed: %v\n", err)
		fmt.Println("Is Redis running? Try: docker start maskan-redis")
		os.Exit(1)
	}
	fmt.Println("Redis connected")

	// Test data - use unique email to avoid duplicate key
	mobile := fmt.Sprintf("0999%07d", time.Now().UnixNano()%10000000)
	otp := "123456"
	email := fmt.Sprintf("test%s@example.com", mobile[7:])
	regData := map[string]interface{}{
		"mobile_number":          mobile,
		"national_identity_code": "1234567890",
		"password":               "Test1234!",
		"birth_date":             "1990-01-15",
		"first_name":             "Test",
		"last_name":              "User",
		"email":                  email,
	}
	regJSON, _ := json.Marshal(regData)

	// Store in Redis (same keys as AuthService uses)
	otpKey := "otp:register:" + mobile
	regKey := "register:data:" + mobile
	ttl := 5 * time.Minute

	if err := rdb.Set(ctx, otpKey, otp, ttl).Err(); err != nil {
		fmt.Printf("Failed to set OTP: %v\n", err)
		os.Exit(1)
	}
	if err := rdb.Set(ctx, regKey, string(regJSON), ttl).Err(); err != nil {
		fmt.Printf("Failed to set registration data: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Stored OTP=%s and registration data for %s\n", otp, mobile)

	// Call VerifyOTP
	reqBody := map[string]string{"mobile_number": mobile, "otp_code": otp}
	bodyBytes, _ := json.Marshal(reqBody)
	resp, err := http.Post(baseURL+"/api/v1/auth/verify-otp", "application/json", bytes.NewReader(bodyBytes))
	if err != nil {
		fmt.Printf("HTTP request failed: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	_ = json.Unmarshal(respBody, &result)

	fmt.Printf("\nVerifyOTP Response (HTTP %d):\n", resp.StatusCode)
	pretty, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(pretty))

	if resp.StatusCode == 200 && result["success"] == true {
		fmt.Println("\n*** SUCCESS: VerifyOTP worked! ***")
	} else {
		fmt.Println("\n*** FAILED ***")
		if errMsg, ok := result["error"].(string); ok {
			fmt.Printf("Error: %s\n", errMsg)
		}
		os.Exit(1)
	}
}

func getEnv(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}
