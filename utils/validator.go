package utils

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

func ValidateStruct(data interface{}) error {
	err := validate.Struct(data)
	if err == nil {
		return nil
	}

	for _, e := range err.(validator.ValidationErrors) {
		switch e.Tag() {
		case "required":
			return fmt.Errorf("%s is required", e.Field())

		case "gt":
			return fmt.Errorf("%s must be greater than %s", e.Field(), e.Param())

		case "lte":
			return fmt.Errorf("%s must be less than or equal to %s", e.Field(), e.Param())

		case "gte":
			return fmt.Errorf("%s must be greater than or equal to %s", e.Field(), e.Param())

		default:
			return fmt.Errorf("invalid %s", e.Field())
		}
	}

	return nil
}
