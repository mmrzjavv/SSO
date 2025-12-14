package sqlserver

import (
	"database/sql"

	"github.com/google/uuid"

	"sso/internal/domain/entity"
	"sso/internal/domain/repository"
)

// UserRepository implements repository.UserRepository for SQL Server
type UserRepository struct {
	db Connection
}

// NewUserRepository creates a new user repository
func NewUserRepository(db Connection) repository.UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user
func (r *UserRepository) Create(user *entity.User) error {
	query := `
		INSERT INTO users (
			id, birth_date, mobile_number, national_identity_code, password_hash,
			first_name, last_name, father_name, gender, death_status,
			id_serie, id_serial, certificate_number, email,
			phone_number_confirmed, is_active, last_login_at,
			shahkar_verification, nid_verification,
			created_at, updated_at
		)
		VALUES (
			@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, @p9, @p10,
			@p11, @p12, @p13, @p14, @p15, @p16, @p17, @p18, @p19, @p20, @p21
		)
	`

	_, err := r.db.GetDB().Exec(query,
		user.ID,
		user.BirthDate,
		user.MobileNumber,
		user.NationalIDCode,
		toNullString(user.PasswordHash),
		toNullStringPtr(user.FirstName),
		toNullStringPtr(user.LastName),
		toNullStringPtr(user.FatherName),
		toNullStringPtr(user.Gender),
		toNullStringPtr(user.DeathStatus),
		toNullStringPtr(user.IDSerie),
		toNullStringPtr(user.IDSerial),
		toNullStringPtr(user.CertificateNumber),
		toNullStringPtr(user.Email),
		user.PhoneNumberConfirmed,
		user.IsActive,
		toNullTime(user.LastLoginAt),
		user.ShahkarVerification,
		user.NIDVerification,
		user.CreatedAt,
		user.UpdatedAt,
	)
	return err
}

// GetByID retrieves a user by ID
func (r *UserRepository) GetByID(id uuid.UUID) (*entity.User, error) {
	query := `
		SELECT 
			CAST(id AS VARCHAR(36)), birth_date, mobile_number, national_identity_code, password_hash,
			first_name, last_name, father_name, gender, death_status,
			id_serie, id_serial, certificate_number, email,
			phone_number_confirmed, is_active, last_login_at,
			shahkar_verification, nid_verification,
			created_at, updated_at
		FROM users
		WHERE id = CAST(@p1 AS UNIQUEIDENTIFIER)
	`

	user := &entity.User{}
	var lastLoginAt sql.NullTime
	var userIDStr string
	var passwordHash, firstName, lastName, fatherName, gender, deathStatus sql.NullString
	var idSerie, idSerial, certificateNumber, email sql.NullString

	err := r.db.GetDB().QueryRow(query, id.String()).Scan(
		&userIDStr,
		&user.BirthDate,
		&user.MobileNumber,
		&user.NationalIDCode,
		&passwordHash,
		&firstName,
		&lastName,
		&fatherName,
		&gender,
		&deathStatus,
		&idSerie,
		&idSerial,
		&certificateNumber,
		&email,
		&user.PhoneNumberConfirmed,
		&user.IsActive,
		&lastLoginAt,
		&user.ShahkarVerification,
		&user.NIDVerification,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	// Parse UUID from string to ensure correct format
	user.ID, err = uuid.Parse(userIDStr)
	if err != nil {
		return nil, err
	}

	// Handle nullable fields
	if passwordHash.Valid {
		user.PasswordHash = passwordHash.String
	}
	if firstName.Valid {
		user.FirstName = &firstName.String
	}
	if lastName.Valid {
		user.LastName = &lastName.String
	}
	if fatherName.Valid {
		user.FatherName = &fatherName.String
	}
	if gender.Valid {
		user.Gender = &gender.String
	}
	if deathStatus.Valid {
		user.DeathStatus = &deathStatus.String
	}
	if idSerie.Valid {
		user.IDSerie = &idSerie.String
	}
	if idSerial.Valid {
		user.IDSerial = &idSerial.String
	}
	if certificateNumber.Valid {
		user.CertificateNumber = &certificateNumber.String
	}
	if email.Valid {
		user.Email = &email.String
	}
	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// GetByEmail retrieves a user by email
func (r *UserRepository) GetByEmail(email string) (*entity.User, error) {
	query := `
		SELECT 
			CAST(id AS VARCHAR(36)), birth_date, mobile_number, national_identity_code, password_hash,
			first_name, last_name, father_name, gender, death_status,
			id_serie, id_serial, certificate_number, email,
			phone_number_confirmed, is_active, last_login_at,
			shahkar_verification, nid_verification,
			created_at, updated_at
		FROM users
		WHERE email = @p1
	`

	user := &entity.User{}
	var lastLoginAt sql.NullTime
	var userIDStr string
	var passwordHash, firstName, lastName, fatherName, gender, deathStatus sql.NullString
	var idSerie, idSerial, certificateNumber, emailVal sql.NullString

	err := r.db.GetDB().QueryRow(query, email).Scan(
		&userIDStr,
		&user.BirthDate,
		&user.MobileNumber,
		&user.NationalIDCode,
		&passwordHash,
		&firstName,
		&lastName,
		&fatherName,
		&gender,
		&deathStatus,
		&idSerie,
		&idSerial,
		&certificateNumber,
		&emailVal,
		&user.PhoneNumberConfirmed,
		&user.IsActive,
		&lastLoginAt,
		&user.ShahkarVerification,
		&user.NIDVerification,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	// Parse UUID from string to ensure correct format
	user.ID, err = uuid.Parse(userIDStr)
	if err != nil {
		return nil, err
	}

	// Handle nullable fields
	if passwordHash.Valid {
		user.PasswordHash = passwordHash.String
	}
	if firstName.Valid {
		user.FirstName = &firstName.String
	}
	if lastName.Valid {
		user.LastName = &lastName.String
	}
	if fatherName.Valid {
		user.FatherName = &fatherName.String
	}
	if gender.Valid {
		user.Gender = &gender.String
	}
	if deathStatus.Valid {
		user.DeathStatus = &deathStatus.String
	}
	if idSerie.Valid {
		user.IDSerie = &idSerie.String
	}
	if idSerial.Valid {
		user.IDSerial = &idSerial.String
	}
	if certificateNumber.Valid {
		user.CertificateNumber = &certificateNumber.String
	}
	if emailVal.Valid {
		user.Email = &emailVal.String
	}
	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// GetByMobileNumber retrieves a user by mobile number
func (r *UserRepository) GetByMobileNumber(mobileNumber string) (*entity.User, error) {
	query := `
		SELECT 
			CAST(id AS VARCHAR(36)), birth_date, mobile_number, national_identity_code, password_hash,
			first_name, last_name, father_name, gender, death_status,
			id_serie, id_serial, certificate_number, email,
			phone_number_confirmed, is_active, last_login_at,
			shahkar_verification, nid_verification,
			created_at, updated_at
		FROM users
		WHERE mobile_number = @p1
	`

	user := &entity.User{}
	var lastLoginAt sql.NullTime
	var userIDStr string
	var passwordHash, firstName, lastName, fatherName, gender, deathStatus sql.NullString
	var idSerie, idSerial, certificateNumber, email sql.NullString

	err := r.db.GetDB().QueryRow(query, mobileNumber).Scan(
		&userIDStr,
		&user.BirthDate,
		&user.MobileNumber,
		&user.NationalIDCode,
		&passwordHash,
		&firstName,
		&lastName,
		&fatherName,
		&gender,
		&deathStatus,
		&idSerie,
		&idSerial,
		&certificateNumber,
		&email,
		&user.PhoneNumberConfirmed,
		&user.IsActive,
		&lastLoginAt,
		&user.ShahkarVerification,
		&user.NIDVerification,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	// Parse UUID from string to ensure correct format
	user.ID, err = uuid.Parse(userIDStr)
	if err != nil {
		return nil, err
	}

	// Handle nullable fields
	if passwordHash.Valid {
		user.PasswordHash = passwordHash.String
	}
	if firstName.Valid {
		user.FirstName = &firstName.String
	}
	if lastName.Valid {
		user.LastName = &lastName.String
	}
	if fatherName.Valid {
		user.FatherName = &fatherName.String
	}
	if gender.Valid {
		user.Gender = &gender.String
	}
	if deathStatus.Valid {
		user.DeathStatus = &deathStatus.String
	}
	if idSerie.Valid {
		user.IDSerie = &idSerie.String
	}
	if idSerial.Valid {
		user.IDSerial = &idSerial.String
	}
	if certificateNumber.Valid {
		user.CertificateNumber = &certificateNumber.String
	}
	if email.Valid {
		user.Email = &email.String
	}
	if lastLoginAt.Valid {
		user.LastLoginAt = &lastLoginAt.Time
	}

	return user, nil
}

// Update updates a user
func (r *UserRepository) Update(user *entity.User) error {
	query := `
		UPDATE users
		SET 
			birth_date = @p1, mobile_number = @p2, national_identity_code = @p3, password_hash = @p4,
			first_name = @p5, last_name = @p6, father_name = @p7, gender = @p8, death_status = @p9,
			id_serie = @p10, id_serial = @p11, certificate_number = @p12, email = @p13,
			phone_number_confirmed = @p14, is_active = @p15, last_login_at = @p16,
			shahkar_verification = @p17, nid_verification = @p18, updated_at = @p19
		WHERE id = @p20
	`

	_, err := r.db.GetDB().Exec(query,
		user.BirthDate,
		user.MobileNumber,
		user.NationalIDCode,
		toNullString(user.PasswordHash),
		toNullStringPtr(user.FirstName),
		toNullStringPtr(user.LastName),
		toNullStringPtr(user.FatherName),
		toNullStringPtr(user.Gender),
		toNullStringPtr(user.DeathStatus),
		toNullStringPtr(user.IDSerie),
		toNullStringPtr(user.IDSerial),
		toNullStringPtr(user.CertificateNumber),
		toNullStringPtr(user.Email),
		user.PhoneNumberConfirmed,
		user.IsActive,
		toNullTime(user.LastLoginAt),
		user.ShahkarVerification,
		user.NIDVerification,
		user.UpdatedAt,
		user.ID,
	)
	return err
}

// Delete deletes a user
func (r *UserRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM users WHERE id = @p1`
	_, err := r.db.GetDB().Exec(query, id)
	return err
}

// Exists checks if a user exists by ID
func (r *UserRepository) Exists(id uuid.UUID) (bool, error) {
	query := `SELECT COUNT(*) FROM users WHERE id = @p1`
	var count int
	err := r.db.GetDB().QueryRow(query, id).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ExistsByEmail checks if a user exists by email
func (r *UserRepository) ExistsByEmail(email string) (bool, error) {
	query := `SELECT COUNT(*) FROM users WHERE email = @p1`
	var count int
	err := r.db.GetDB().QueryRow(query, email).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// ExistsByMobileNumber checks if a user exists by mobile number
func (r *UserRepository) ExistsByMobileNumber(mobileNumber string) (bool, error) {
	query := `SELECT COUNT(*) FROM users WHERE mobile_number = @p1`
	var count int
	err := r.db.GetDB().QueryRow(query, mobileNumber).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
