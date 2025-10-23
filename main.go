package main

import "fmt"

func main() {
	var num int

	fmt.Print("Введите целое число: ")
	_, err := fmt.Scan(&num)
	if err != nil {
		fmt.Println("Ну вот, ты все сломал:", err)
		return
	}

	if num >= 12307 {
		fmt.Printf("Введенное число %d больше или равно 12307\n", num)
		fmt.Printf("Финальный результат: %d\n", num)
		return
	}

	for num < 12307 {
		fmt.Printf("Текущее число: %d --> ", num)

		if num < 0 {
			num = num * -1
			fmt.Printf("Число < 0, num * -1 --> %d\n", num)
		} else if num%7 == 0 {
			num = num * 39
			fmt.Printf("Кратно 7, num * 39 --> %d\n", num)
		} else if num%9 == 0 {
			num = num*13 + 1
			fmt.Printf("Кратно 9, num * 13 + 1 --> %d\n", num)
			continue
		} else {
			num = (num + 2) * 3
			fmt.Printf("Не подходит под остальные условия, (num + 2) * 3 --> %d\n", num)
		}

		if num%13 == 0 && num%9 == 0 {
			fmt.Println("\nservice error")
			return
		} else {
			num++
			fmt.Printf("Прибавляем 1 --> %d\n", num)
		}
	}

	fmt.Println("\n----------------------")
	fmt.Printf(" Цикл завершен!\n")
	fmt.Printf(" Результат в разных форматах:\n")
	fmt.Printf("   Десятичный: %d\n", num)
	fmt.Printf("   Шестнадцатеричный: 0x%X\n", num)
	fmt.Printf("   Двоичный: %b\n", num)
	fmt.Println("\n----------------------")
}
