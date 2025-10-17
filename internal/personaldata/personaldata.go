package personaldata

import "fmt"

type Personal struct {
	// Создайте экспортируемую структуру Personal, у которой три поля:
	// Name — имя пользователя;
	// Weight— вес пользователя;
	// Height — рост пользователя.
	// Эта структура будет встроена в другие структуры.
	Name   string
	Weight float64
	Height float64
}

func (p Personal) Print() {
	// Cигнатура метода:
	//func (p Personal) Print()
	//Метод ничего не принимает и ничего не возвращает. Он просто выводит данные структуры на экран вот в таком виде:
	//Имя: <Имя_пользователя>
	//Вес: <Вес_пользователя>
	//Рост: <Рост_пользователя>
	fmt.Printf("Имя: %s\n", p.Name)
	fmt.Printf("Вес: %.2f кг.\n", p.Weight)
	fmt.Printf("Рост: %.2f м.\n", p.Height)
}
