package main

import (
	"fmt"
	"reflect"
)

func main() {
	c := struct{ value int }{value: 1}
	field := reflect.ValueOf(&c).Elem().FieldByName("value")

	fmt.Println(field.Int())
	fmt.Println(field.CanAddr(), field.CanSet(), field.CanInterface())
	field.SetInt(2) // намеренная паника
}
