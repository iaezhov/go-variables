package main

import (
	"fmt"
	"math"
)

const IMTPower float64 = 2

func main() {
	fmt.Println("___ Калькулятор индекса массы тела ___")
	for {
		userWeight, userHeight := getUserInput()
		IMT := calculateIMT(userWeight, userHeight)
		outputResult(IMT)
		isRepeat := checkRepeatCalculation()
		if !isRepeat {
			break
		}
	}
}

func getUserInput() (float64, float64) {
	var userHeight float64
	var userWeight float64
	fmt.Print("Введите свой рост(см): ")
	fmt.Scan(&userHeight)
	fmt.Print("Введите свой вес(кг): ")
	fmt.Scan(&userWeight)
	return userWeight, userHeight
}

func calculateIMT(userWeight float64, userHeight float64) float64 {
	return userWeight / math.Pow(userHeight/100, IMTPower)
}

func outputResult(IMT float64) {
	result := fmt.Sprintf("Ваш индекс массы тела: %v", IMT)
	fmt.Println(result)
	switch {
	case IMT < 16:
		fmt.Println("Сильный дефицит массы тела")
	case IMT < 18.5:
		fmt.Println("Дефицит массы тела")
	case IMT < 25:
		fmt.Println("✨ Норма")
	case IMT < 30:
		fmt.Println("Избыточная масса тела")
	case IMT < 35:
		fmt.Println("Ожирение 1-й степени")
	case IMT < 40:
		fmt.Println("Ожирение 2-й степени")
	default:
		fmt.Println("Ожирение 3-й степени")
	}
}

func checkRepeatCalculation() bool {
	var userChoise string
	fmt.Print("Сделать еще расчет? (y/n):")
	fmt.Scan(&userChoise)
	if userChoise == "y" || userChoise == "Y" {
		return true
	}
	return false
}
