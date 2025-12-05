package validator_test

import (
	"fmt"
	"testing"

	. "github.com/victorbetoni/goval/mappers"
	. "github.com/victorbetoni/goval/operator"
	. "github.com/victorbetoni/goval/predicate"
	"github.com/victorbetoni/goval/validator"
)

func TestValidation(t *testing.T) {
	person := struct {
		Name    string
		Age     int
		Address struct {
			Street string
			Number int
		}
	}{
		Name: "Victor",
		Age:  10,
		Address: struct {
			Street string
			Number int
		}{
			Street: "Michigan Avenue",
			Number: 0,
		},
	}
	validator := validator.Validator{
		"Name": {
			Validator:      NewMapped(STR_LEN, Less, 10),
			Optional:       true,
			InvalidMessage: "name must be shorter than 12 characters",
		},
		"Age": {
			Validator:      New(Greater, 18),
			InvalidMessage: "age must be greater than 18",
		},
		"Address": {
			Validator: validator.Validator{
				"Street": {
					Validator:      And(NewMapped(STR_LEN, Greater, 10), NewMapped(STR_LEN, Less, 20)),
					InvalidMessage: "address street length must be between 10 and 20",
				},
				"Number": {
					Validator:      Or(New(Eq, 293), New(Less, 290)),
					InvalidMessage: "address number must be equal to 293 or less than 290",
				},
			},
		},
	}
	fmt.Println(validator.Validate(person))
}
