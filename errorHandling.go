package main

import "reflect"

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
	var err []string

}
