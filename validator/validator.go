package validator

import (
	"reflect"

	"github.com/victorbetoni/goval/predicate"
)

type Validator map[string]Option

type Option struct {
	Validator       interface{} // can be a validator or predicate
	InvalidMessage  string
	NotFoundMessage *string
	Optional        bool
}

type Result struct {
	Ok     bool
	Errors []string
}

func (v Validator) Validate(value any) Result {
	errors := make([]string, 0)
	val := reflect.ValueOf(value)
	for k, v := range v {
		field := val.FieldByName(k)
		if !field.IsValid() {
			if v.Optional {
				continue
			}
			if v.NotFoundMessage == nil {
				errors = append(errors, v.InvalidMessage)
			} else {
				errors = append(errors, *v.NotFoundMessage)
			}
			continue
		}

		innerVal := field.Interface()

		switch n := v.Validator.(type) {
		case predicate.Predicate[any]:
			if !n(innerVal) {
				errors = append(errors, v.InvalidMessage)
			}
		case Validator:
			errs := n.Validate(innerVal)
			if !errs.Ok {
				errors = append(errors, errs.Errors...)
			}
		}
	}
	return Result{
		Ok:     len(errors) == 0,
		Errors: errors,
	}
}
