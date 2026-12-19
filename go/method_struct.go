package main

import "fmt"

type Student struct{
	name string
	age int
}

func (s Student) getinfo(){
	fmt.Println(s.name, s.age)
}

func one() string{
	fmt.Print("1")
	return "heeeeeee"
}
func two() string{
	fmt.Print("2")
	return "heeeeeee"
}
func three() string{
	fmt.Print("3")
	return "heeeeeee"
}

// func main(){
// 	defer one();
// 	raihan:= Student{name: "raihan sharif",age: 23}
// 	raihan.getinfo()
// 	defer two()
// 	defer three()

// }