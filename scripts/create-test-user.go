package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"

	"sso/internal/domain/entity"
	"sso/internal/infrastructure/persistence/sqlserver"
	"sso/internal/infrastructure/security"
)

func main() {
	// Get connection string from environment
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	if dbConnStr == "" {
		log.Fatal("DB_CONNECTION_STRING environment variable is required")
	}

	// Connect to database
	dbConfig := sqlserver.Config{
		ConnectionString: dbConnStr,
		MaxOpenConns:     10,
		MaxIdleConns:    5,
	}

	dbConn, err := sqlserver.NewConnection(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	// Initialize hasher
	hasher := security.NewArgon2idHasher()

	// Create test user with sample data
	mobileNumber := "09123456789"
	nationalIDCode := "1234567890"
	password := "Test1234!"
	
	// Sample optional fields
	firstName := "علی"
	lastName := "احمدی"
	fatherName := "محمد"
	gender := "male"
	email := "test@example.com"
	idSerie := "12345"
	idSerial := "67890"
	certificateNumber := "CERT123456"

	// Hash password
	passwordHash, err := hasher.Hash(password)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	// Create user entity with birth date (1990-01-15)
	birthDate := time.Date(1990, 1, 15, 0, 0, 0, 0, time.UTC)
	userID := uuid.New()
	user := entity.NewUser(userID, birthDate, mobileNumber, nationalIDCode, passwordHash)

	// Set optional fields
	user.FirstName = &firstName
	user.LastName = &lastName
	user.FatherName = &fatherName
	user.Gender = &gender
	user.Email = &email
	user.IDSerie = &idSerie
	user.IDSerial = &idSerial
	user.CertificateNumber = &certificateNumber
	user.PhoneNumberConfirmed = true
	user.ShahkarVerification = true
	user.NIDVerification = true

	// Create repository
	userRepo := sqlserver.NewUserRepository(dbConn)

	// Check if user exists by mobile number
	exists, err := userRepo.ExistsByMobileNumber(mobileNumber)
	if err != nil {
		log.Fatalf("Failed to check user existence: %v", err)
	}

	if exists {
		fmt.Printf("User with mobile number %s already exists\n", mobileNumber)
		return
	}

	// Create user
	err = userRepo.Create(user)
	if err != nil {
		log.Fatalf("Failed to create user: %v", err)
	}

	fmt.Printf("Test user created successfully!\n")
	fmt.Printf("Mobile Number: %s\n", mobileNumber)
	fmt.Printf("National ID Code: %s\n", nationalIDCode)
	fmt.Printf("Password: %s\n", password)
	fmt.Printf("User ID: %s\n", userID.String())
	fmt.Printf("First Name: %s\n", firstName)
	fmt.Printf("Last Name: %s\n", lastName)
	fmt.Printf("Email: %s\n", email)
}

