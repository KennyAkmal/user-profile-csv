package main

import (
	"fmt"
	"reflect"
	"regexp"
)

type User struct {
	username string `regexp:"^[^@\\s]+@[^@\\s]+\\.[^@\\s]+$" max:"12"`
	email    string `regexp:"^[^@\\s]+@[^@\\s]+\\.[^@\\s]+$"`
	password string
}

func errHan(v any) []string {
	validate := reflect.ValueOf(v)
	if validate.Kind() == reflect.Pointer {
		v = validate.Elem()
	}
	typ := validate.Type()
	var erorrs []string

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		ragexpat := field.Tag.Get("regexp")

		if ragexpat == "" {
			continue
		}
		Valfield := validate.Field(i)
		if Valfield.Kind() != reflect.String {
			erorrs = append(erorrs, fmt.Sprintf("%s: tag regexp hanya untuk string", field.Name))
			continue
		}
		re, err := regexp.Compile(ragexpat)
		if err != nil {
			erorrs = append(erorrs, fmt.Sprintf("%s: pola regexp tidak valid"))
			continue
		}
		if !re.MatchString(Valfield.String()) {
			erorrs = append(erorrs, fmt.Sprintf("%s: tidak sesuai format"), field.Name)
		}
	}
	return erorrs
}
