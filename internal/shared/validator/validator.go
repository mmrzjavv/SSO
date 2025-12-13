package validator

// Validator provides validation functionality
type Validator interface {
	Validate(interface{}) error
	ValidateStruct(interface{}) error
}
