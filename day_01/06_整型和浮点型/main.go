package main

import (
	"fmt"
	"reflect"
)

func main() {
	//var x int16 = 127
	//var b = 2
	//fmt.Println(x, b)
	//var f1 float32 = 3.0123
	//var f2 float64 = 3.0123
	//fmt.Println(f1, reflect.TypeOf(f1))
	//fmt.Println(f1, reflect.TypeOf(f2))
	//var f3 = 2e10
	//fmt.Println(f1, reflect.TypeOf(f3))
	name := "zhou"
	c2 := name == "zhou"
	fmt.Println(c2, reflect.TypeOf(c2))
}
