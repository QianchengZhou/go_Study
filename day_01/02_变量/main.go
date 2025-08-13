package main

import "fmt"

func main() {
	// 声明变量   var
	var age int
	fmt.Println(age) // 默认0
	age = 25
	fmt.Println(age)
	age = age + 1
	fmt.Println(age)

	//声明并赋值
	var name = "zhou"
	fmt.Println(name)

	name2 := "chen"
	fmt.Println(name2)

	// 声明多个变量
	/*	var a int
		var b string
		var c bool*/
	//var (
	//	a int
	//	b string
	//	c bool
	//)
	//var a, b, c = "zhou", 25, false
	//fmt.Println(a, b, c)
	a, b, c := "zhou", 25, false
	fmt.Println(a, b, c)

	// 声明多个变量并赋值
}
