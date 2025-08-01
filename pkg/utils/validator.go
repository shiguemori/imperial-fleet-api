package utils

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
	
	"imperial-fleet-api/pkg/errors"
)

// ValidateStruct validates a struct and returns validation errors
func ValidateStruct(obj interface{}) error {
	if err := binding.Validator.ValidateStruct(obj); err != nil {
		var validationErrors []errors.ValidationError

		if validatorErrors, ok := err.(validator.ValidationErrors); ok {
			for _, fieldErr := range validatorErrors {
				validationErrors = append(validationErrors, errors.ValidationError{
					Field:   getJSONFieldName(obj, fieldErr.Field()),
					Message: getValidationMessage(fieldErr),
				})
			}
		}

		return errors.NewValidationError(validationErrors)
	}

	return nil
}

// getJSONFieldName gets the JSON field name from struct field name
func getJSONFieldName(obj interface{}, fieldName string) string {
	objType := reflect.TypeOf(obj)
	if objType.Kind() == reflect.Ptr {
		objType = objType.Elem()
	}

	field, found := objType.FieldByName(fieldName)
	if !found {
		return strings.ToLower(fieldName)
	}

	jsonTag := field.Tag.Get("json")
	if jsonTag == "" {
		return strings.ToLower(fieldName)
	}

	// Handle json tag with options like "name,omitempty"
	jsonName := strings.Split(jsonTag, ",")[0]
	if jsonName == "-" {
		return strings.ToLower(fieldName)
	}

	return jsonName
}

// getValidationMessage returns a human-readable validation message
func getValidationMessage(fieldErr validator.FieldError) string {
	field := fieldErr.Field()
	tag := fieldErr.Tag()
	param := fieldErr.Param()

	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", field, param)
	case "max":
		return fmt.Sprintf("%s must be at most %s characters long", field, param)
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters long", field, param)
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, param)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, param)
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, param)
	case "lt":
		return fmt.Sprintf("%s must be less than %s", field, param)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, param)
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", field)
	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)
	case "numeric":
		return fmt.Sprintf("%s must be numeric", field)
	case "alpha":
		return fmt.Sprintf("%s must contain only letters", field)
	case "alphanum":
		return fmt.Sprintf("%s must contain only letters and numbers", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// RegisterCustomValidators registers custom validation rules
func RegisterCustomValidators() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// Register custom validation for spaceship status
		err := v.RegisterValidation("spaceship_status", validateSpaceshipStatus)
		if err != nil {
			fmt.Printf("Error registering custom validator: %v\n", err)
			return
		}
	}
}

// validateSpaceshipStatus validates spaceship status values
func validateSpaceshipStatus(fl validator.FieldLevel) bool {
	status := fl.Field().String()
	validStatuses := []string{"operational", "damaged", "destroyed", "maintenance"}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}

	return false
}
