package main

import (
	"fmt"
)

func main() {

	fmt.Println("-----1----")
	var Id int = 1
	var name string = "Aloha"
	var age int = 10
	user := NewUser(Id, name, age)
	fmt.Println(user)
	fmt.Println("-----2----")
	var x = 45
	var y = 67
	point := NewPoint(x, y)
	fmt.Printf("point %v", point)
	fmt.Println("-----3----")
	var r Rectangle
	r.Heigth = 4
	r.Width = 5
	fmt.Println(Area(r))
	fmt.Println("-----14----")
	t := ClockTime{Hour: 12, Minute: 60}
	fmt.Println(NormalizeTime(t))
	t = ClockTime{Hour: 0, Minute: 120}
	// t = ClockTime{Hour: 22, Minute: 180}
	fmt.Println(NormalizeTime(t))
	fmt.Println("-----14----")
	user2 := []User{
		User{ID: 1, Name: "lox", Age: 18, Email: "423"},
		User{ID: 2, Name: "lox2", Age: 18, Email: "423"},
		User{ID: 3, Name: "lox3", Age: 18, Email: "423"},
		User{ID: 3, Name: "lox4", Age: 18, Email: "423"},
	}
	fmt.Println(IndexUsers(user2))
}
