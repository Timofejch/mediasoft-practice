package main

import "fmt"

type Employee struct {
	Name     string
	Age      int
	Position string
	Salary   int
}

var commands = `
1 - Добавить сотрудника
2 - Удалить сотрудника
3 - Показать сотрудников
4 - Выход
`

func main() {
	const size = 512

	empls := [size]*Employee{}

	for {
		var cmd int

		fmt.Println(commands)
		fmt.Scan(&cmd)

		switch cmd {

		case 1:
			empl := new(Employee)

			fmt.Print("Имя: ")
			fmt.Scan(&empl.Name)

			fmt.Print("Возраст: ")
			fmt.Scan(&empl.Age)

			fmt.Print("Должность: ")
			fmt.Scan(&empl.Position)

			fmt.Print("Зарплата: ")
			fmt.Scan(&empl.Salary)

			for i := 0; i < size; i++ {
				if empls[i] == nil {
					empls[i] = empl
					break
				}
			}

		case 2:
			var index int

			fmt.Print("Номер сотрудника для удаления: ")
			fmt.Scan(&index)

			index--

			if index >= 0 && index < size && empls[index] != nil {
				empls[index] = nil
				fmt.Println("Сотрудник удалён")
			} else {
				fmt.Println("Сотрудник не найден")
			}

		case 3:
			fmt.Println("Список сотрудников:")

			number := 1

			for i := 0; i < size; i++ {
				if empls[i] != nil {
					fmt.Printf(
						"%d. %s, %d лет, %s, зарплата %d\n",
						number,
						empls[i].Name,
						empls[i].Age,
						empls[i].Position,
						empls[i].Salary,
					)
					number++
				}
			}
		case 4:
			return
		}
	}
}
