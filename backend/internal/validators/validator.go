// Package validators wires go-playground/validator into Echo and translates its
// errors into the API's field-level error format.
package validators

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/rera/property-platform/backend/internal/dto"
)

type Validator struct {
	v *validator.Validate
}

func New() *Validator {
	v := validator.New()
	// Report the JSON name of a field so API clients see the name they sent.
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" || name == "" {
			return fld.Name
		}
		return name
	})
	_ = v.RegisterValidation("mobile", validateIndianMobile)
	return &Validator{v: v}
}

// Validate satisfies echo.Validator.
func (val *Validator) Validate(i any) error {
	return val.v.Struct(i)
}

// Errors converts a validator error into the API field-error list. It returns
// nil when err is not a validation error.
func Errors(err error) []dto.FieldError {
	var ve validator.ValidationErrors
	if !asValidationErrors(err, &ve) {
		return nil
	}
	out := make([]dto.FieldError, 0, len(ve))
	for _, fe := range ve {
		out = append(out, dto.FieldError{Field: fieldPath(fe), Message: message(fe)})
	}
	return out
}

// fieldPath is the field as the client sent it, nested fields included:
// "pincode", "configurations[0].price", "rental.monthly_rent".
func fieldPath(fe validator.FieldError) string {
	ns := fe.Namespace()
	if i := strings.Index(ns, "."); i >= 0 {
		return ns[i+1:]
	}
	return fe.Field()
}

// fieldLabels are the words the forms use for each field.
var fieldLabels = map[string]string{
	"name": "Title", "full_name": "Full name", "city_id": "City", "locality_id": "Locality",
	"property_type": "Property type", "construction_status": "Construction status",
	"pincode": "Pincode", "address": "Address", "description": "Description",
	"possession_date": "Possession date", "brokerage_details": "Brokerage",
	"meta_title": "Meta title", "meta_description": "Meta description",
	"carpet_area": "carpet area", "built_up_area": "built-up area", "super_built_up_area": "super built-up area",
	"price": "price", "bedrooms": "bedrooms", "bathrooms": "bathrooms", "balconies": "balconies",
	"number_of_units": "units available", "availability": "availability",
	"monthly_rent": "Monthly rent", "security_deposit": "Security deposit", "deposit_months": "Deposit months",
	"maintenance_amount": "Maintenance", "available_from": "Available from", "min_lease_months": "Minimum lease",
	"max_lease_months": "Maximum lease", "notice_period_days": "Notice period",
	"furnishing_type": "Furnishing", "tenant_preference": "Preferred tenants",
	"registration_number": "RERA registration number", "registration_date": "RERA registration date",
	"completion_date": "RERA completion date", "mobile": "Mobile number", "email": "Email", "password": "Password",
}

// Label names a field in words: "Pincode", "Unit 2 price", "Monthly rent".
func Label(path string) string {
	parts := strings.Split(path, ".")
	words := make([]string, 0, len(parts))
	for _, part := range parts {
		base, index := part, ""
		if i := strings.Index(part, "["); i >= 0 {
			base, index = part[:i], strings.Trim(part[i:], "[]")
		}
		switch base {
		case "configurations":
			n := 1
			fmt.Sscan(index, &n)
			words = append(words, fmt.Sprintf("Unit %d", n+1))
			continue
		case "rental", "rera":
			continue
		}
		if l, ok := fieldLabels[base]; ok {
			words = append(words, l)
		} else {
			words = append(words, strings.ReplaceAll(base, "_", " "))
		}
	}
	out := strings.Join(words, " ")
	if out == "" {
		return path
	}
	return strings.ToUpper(out[:1]) + out[1:]
}

// Summary is one sentence naming every field to correct.
func Summary(errs []dto.FieldError) string {
	if len(errs) == 0 {
		return "Please check the form"
	}
	items := make([]string, 0, len(errs))
	for _, e := range errs {
		items = append(items, Label(e.Field)+": "+strings.ToLower(e.Message[:1])+e.Message[1:])
	}
	return "Please correct " + strings.Join(items, "; ") + "."
}

func asValidationErrors(err error, target *validator.ValidationErrors) bool {
	if ve, ok := err.(validator.ValidationErrors); ok {
		*target = ve
		return true
	}
	return false
}

func message(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "This field is required"
	case "required_without":
		return fmt.Sprintf("This field is required when %s is absent", fe.Param())
	case "email":
		return "Invalid email address"
	case "mobile":
		return "Invalid mobile number"
	case "min":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("Must be at least %s characters", fe.Param())
		}
		return fmt.Sprintf("Must be at least %s", fe.Param())
	case "max":
		if fe.Kind() == reflect.String {
			return fmt.Sprintf("Must be at most %s characters", fe.Param())
		}
		return fmt.Sprintf("Must be at most %s", fe.Param())
	case "len":
		if fe.Field() == "pincode" {
			return fmt.Sprintf("Must be exactly %s digits", fe.Param())
		}
		return fmt.Sprintf("Must be exactly %s characters", fe.Param())
	case "gt":
		return fmt.Sprintf("Must be more than %s", fe.Param())
	case "datetime":
		return "Must be a valid date"
	case "oneof":
		return fmt.Sprintf("Must be one of: %s", strings.ReplaceAll(fe.Param(), " ", ", "))
	case "gte":
		return fmt.Sprintf("Must be %s or greater", fe.Param())
	case "lte":
		return fmt.Sprintf("Must be %s or less", fe.Param())
	case "url":
		return "Must be a valid URL"
	default:
		return "Invalid value"
	}
}

// validateIndianMobile accepts 10-digit Indian numbers, optionally prefixed with
// +91 or 0.
func validateIndianMobile(fl validator.FieldLevel) bool {
	s := strings.TrimSpace(fl.Field().String())
	s = strings.TrimPrefix(s, "+91")
	s = strings.TrimPrefix(s, "91")
	s = strings.TrimPrefix(s, "0")
	if len(s) != 10 {
		return false
	}
	if s[0] < '6' || s[0] > '9' {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// NormalizeMobile strips country-code and leading-zero prefixes so a number is
// stored in exactly one canonical 10-digit form.
func NormalizeMobile(s string) string {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.TrimPrefix(s, "+91")
	if len(s) == 12 && strings.HasPrefix(s, "91") {
		s = s[2:]
	}
	if len(s) == 11 && strings.HasPrefix(s, "0") {
		s = s[1:]
	}
	return s
}
