package validation

import (
	"regexp"

	"github.com/go-playground/validator/v10"
)

var Validate = validator.New()

func contactname(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	matched, _ := regexp.MatchString(`^[a-zA-Z -]{1,64}$`, value)
	return matched
}

func contactmessage(fl validator.FieldLevel) bool {
	value := fl.Field().String()
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9-.\, ']{10,128}$`, value)
	return matched
}

func init() {
	Validate.RegisterValidation("contactname", contactname)
	Validate.RegisterValidation("contactmessage", contactmessage)
}
