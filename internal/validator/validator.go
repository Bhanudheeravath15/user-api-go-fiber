// Package validator provides a singleton go-playground/validator instance
// with project-specific rules registered once at startup.
package validator

import (
	"sync"
	"time"

	"github.com/go-playground/validator/v10"
)

var (
	once     sync.Once
	instance *validator.Validate
)

// New returns a singleton validator instance with all custom rules
// already registered. Avoids the cost of repeated reflection setup
// on every request.
func New() *validator.Validate {
	once.Do(func() {
		instance = validator.New(validator.WithRequiredStructEnabled())

		// DOB must not be in the future.
		_ = instance.RegisterValidation("dob_not_future", dobNotFuture)
	})
	return instance
}

// dobNotFuture ensures the date string is not a future date.
func dobNotFuture(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	t, err := time.Parse("2006-01-02", val)
	if err != nil {
		return false
	}
	return !t.After(time.Now())
}

// ParseErrors converts a validator.ValidationErrors into a human-readable
// map keyed by field name.
func ParseErrors(err error) map[string]string {
	errs := make(map[string]string)
	for _, e := range err.(validator.ValidationErrors) {
		errs[e.Field()] = msgForTag(e.Tag(), e.Param())
	}
	return errs
}

func msgForTag(tag, param string) string {
	switch tag {
	case "required":
		return "this field is required"
	case "min":
		return "must be at least " + param + " characters"
	case "max":
		return "must be at most " + param + " characters"
	case "datetime":
		return "must be a valid date in format YYYY-MM-DD"
	case "dob_not_future":
		return "date of birth cannot be in the future"
	default:
		return "invalid value"
	}
}
