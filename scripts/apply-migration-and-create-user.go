package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"

	"sso/internal/domain/entity"
	"sso/internal/infrastructure/persistence/sqlserver"
	"sso/internal/infrastructure/security"
)

func main() {
	// Load .env file if it exists
	_ = godotenv.Load()

	// Get connection string from environment
	dbConnStr := os.Getenv("DB_CONNECTION_STRING")
	if dbConnStr == "" {
		// Default connection string for local development
		dbConnStr = "Server=localhost;Initial Catalog=maskansso;Persist Security Info=True;User ID=sa;Password=Moh8357344;TrustServerCertificate=True"
		log.Println("Using default connection string (localhost:1433).")
		log.Println("To override, set DB_CONNECTION_STRING environment variable or create .env file.")
	} else {
		// If connection string uses 'sqlserver' (Docker service name), try replacing with localhost for local execution
		if contains(dbConnStr, "Server=sqlserver") {
			log.Println("Connection string uses 'sqlserver' (Docker service name).")
			log.Println("Trying 'localhost' instead for local execution...")
			dbConnStr = replaceServer(dbConnStr, "sqlserver", "localhost")
		}
	}

	// Connect to database
	dbConfig := sqlserver.Config{
		ConnectionString: dbConnStr,
		MaxOpenConns:     10,
		MaxIdleConns:     5,
	}

	dbConn, err := sqlserver.NewConnection(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer dbConn.Close()

	fmt.Println("✅ Connected to database successfully!")

	// Step 1: Run migrations
	fmt.Println("\n📦 Running migrations...")
	migrator := sqlserver.NewMigrator(dbConn)
	migrationsPath := "./internal/infrastructure/persistence/sqlserver/migrations"

	if _, err := os.Stat(migrationsPath); err != nil {
		log.Fatalf("Migrations directory not found: %v", err)
	}

	if err := migrator.RunMigrations(migrationsPath); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}
	fmt.Println("✅ Migrations completed successfully!")

	// Step 2: Verify columns exist
	fmt.Println("\n🔍 Verifying database schema...")
	verifyColumns(dbConn.GetDB())

	// Step 3: Create test user
	fmt.Println("\n👤 Creating test user...")
	createTestUser(dbConn)

	fmt.Println("\n✅ All done!")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			(len(s) > len(substr) &&
				(s[:len(substr)] == substr ||
					s[len(s)-len(substr):] == substr ||
					containsInMiddle(s, substr))))
}

func containsInMiddle(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func replaceServer(connStr, oldServer, newServer string) string {
	// Replace Server=oldServer with Server=newServer
	oldPattern := "Server=" + oldServer
	newPattern := "Server=" + newServer
	result := ""
	i := 0
	for i < len(connStr) {
		if i+len(oldPattern) <= len(connStr) && connStr[i:i+len(oldPattern)] == oldPattern {
			result += newPattern
			i += len(oldPattern)
		} else {
			result += string(connStr[i])
			i++
		}
	}
	return result
}

func verifyColumns(db *sql.DB) {
	requiredColumns := []string{
		"birth_date", "mobile_number", "national_identity_code",
		"first_name", "last_name", "father_name", "gender", "death_status",
		"id_serie", "id_serial", "certificate_number",
		"phone_number_confirmed", "shahkar_verification", "nid_verification",
	}

	query := `
		SELECT COLUMN_NAME, DATA_TYPE, IS_NULLABLE
		FROM INFORMATION_SCHEMA.COLUMNS
		WHERE TABLE_NAME = 'users' AND TABLE_SCHEMA = 'dbo'
		ORDER BY COLUMN_NAME
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Fatalf("Failed to query columns: %v", err)
	}
	defer rows.Close()

	existingColumns := make(map[string]bool)
	for rows.Next() {
		var colName, dataType, isNullable string
		if err := rows.Scan(&colName, &dataType, &isNullable); err != nil {
			log.Fatalf("Failed to scan column: %v", err)
		}
		existingColumns[colName] = true
		fmt.Printf("  ✓ Found column: %s (%s, nullable: %s)\n", colName, dataType, isNullable)
	}

	// Check for missing columns
	missing := []string{}
	for _, col := range requiredColumns {
		if !existingColumns[col] {
			missing = append(missing, col)
		}
	}

	if len(missing) > 0 {
		fmt.Printf("\n❌ Missing columns: %v\n", missing)
		log.Fatal("Database schema is incomplete. Please check migration errors.")
	}

	fmt.Println("✅ All required columns exist!")
}

func createTestUser(dbConn sqlserver.Connection) {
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
		fmt.Printf("⚠️  User with mobile number %s already exists\n", mobileNumber)
		fmt.Println("   Skipping user creation...")
		return
	}

	// Create user
	err = userRepo.Create(user)
	if err != nil {
		log.Fatalf("Failed to create user: %v", err)
	}

	fmt.Printf("✅ Test user created successfully!\n")
	fmt.Printf("   Mobile Number: %s\n", mobileNumber)
	fmt.Printf("   National ID Code: %s\n", nationalIDCode)
	fmt.Printf("   Password: %s\n", password)
	fmt.Printf("   User ID: %s\n", userID.String())
	fmt.Printf("   First Name: %s\n", firstName)
	fmt.Printf("   Last Name: %s\n", lastName)
	fmt.Printf("   Email: %s\n", email)
}
