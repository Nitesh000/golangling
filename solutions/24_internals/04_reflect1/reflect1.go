// reflect1: How do struct tags work? (one possible solution)

package reflect1

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"time"
)

var ErrTarget = errors.New("target must be a pointer to a struct")

// Load sets all fields of target with an env tag. lookup is like os.LookupEnv.
// If a variable isn't set, the default tag counts, and without one the field
// keeps its value. The types string, int, bool and time.Duration are supported.
// Errors contain the name of the variable.
func Load(target any, lookup func(name string) (string, bool)) error {
	v := reflect.ValueOf(target)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return ErrTarget
	}
	v = v.Elem()
	for i := range v.NumField() {
		f := v.Type().Field(i)
		name, ok := f.Tag.Lookup("env")
		if !ok {
			continue
		}
		text, ok := lookup(name)
		if !ok {
			if text, ok = f.Tag.Lookup("default"); !ok {
				continue
			}
		}
		if err := set(v.Field(i), text); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func set(fv reflect.Value, text string) error {
	if !fv.CanSet() {
		return errors.New("the field is not exported")
	}
	switch {
	case fv.Type() == reflect.TypeFor[time.Duration]():
		d, err := time.ParseDuration(text)
		if err != nil {
			return err
		}
		fv.SetInt(int64(d))
	case fv.Kind() == reflect.String:
		fv.SetString(text)
	case fv.Kind() == reflect.Int:
		n, err := strconv.Atoi(text)
		if err != nil {
			return err
		}
		fv.SetInt(int64(n))
	case fv.Kind() == reflect.Bool:
		b, err := strconv.ParseBool(text)
		if err != nil {
			return err
		}
		fv.SetBool(b)
	default:
		return fmt.Errorf("type %s is not supported", fv.Type())
	}
	return nil
}
