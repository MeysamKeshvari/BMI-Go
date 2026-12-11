package main

import "fmt"

const (
	Thinness   = "Thinness"
	Normal     = "Normal"
	Overweight = "Overweight"
)

func main() {
	var BMI float64
	var weight float64 = 96  //kg
	var height float64 = 181 //centimeter
	height = height / 100
	BMI = weight / (height * height)

	switch {
	case BMI < 18.5:
		fmt.Println(Thinness)
	case BMI >= 18.5 && BMI <= 24.9:
		fmt.Println(Normal)
	case BMI > 25:
		fmt.Println(Overweight)
	}
	fmt.Printf("your BMI:%v -> Weight:%v , Height:%v", BMI, weight, height)
}
