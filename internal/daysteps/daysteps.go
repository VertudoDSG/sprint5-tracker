package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	//Создайте экспортируемую структуру DaySteps, которая содержит следующие поля:
	//Steps int — количество шагов.
	//Duration time.Duration — длительность прогулки.
	//personaldata.Personal — встроенная структура Personal из пакета personaldata, у которой есть метод Print().
	//Теперь создадим метод, который будет парсить строку с данными о прогулке.
	Steps    int
	Duration time.Duration
	personaldata.Personal
	TrainingType string
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	// Метод парсит строку с данными формата "678,0h50m" и записывает данные в соответствующие поля структуры DaySteps.
	//Сигнатура метода:
	//func (ds *DaySteps) Parse(datastring string) (err error)
	//Метод принимает строку формата "678,0h50m". Мы используем указатель на структуру (ds *DaySteps), так как будем записывать в неё данные. Метод возвращает ошибку.
	//Попробуйте сами реализовать метод без представленного нами алгоритма.
	//Подсказка: Используйте полученные знания и навыки при реализации подобного метода в пакете trainings и при выполнении задания 4 спринта.

	// разделить строку на части, проверить длину и оишбки7 при налиии вернуть
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("incorrect input: expected 2 fields, got %d", len(parts))
	}

	// преобразовываем первый элемент (шаги) слайса в тип int
	// проверяем на ошибки и записываем в поле Steps
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("ошибка при парсинге шагов: %w", err)
	}
	ds.Steps = steps
	// валидация: количество шагов должно быть > 0
	if ds.Steps <= 0 {
		return fmt.Errorf("ошибка: количество шагов должно быть больше 0")
	}

	// преобразовываем второй элемент (время) слайса в тип time.Duration
	// проверяем на ошибки и записываем в поле Duration
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("ошибка при парсинге времени: %w", err)
	}
	ds.Duration = duration
	// валидация: длительность должна быть > 0
	if ds.Duration <= 0 {
		return fmt.Errorf("ошибка: длительность должна быть больше 0")
	}

	ds.TrainingType = "Ходьба"

	return nil

}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	//Метод формирует и возвращает строку с данными о прогулке.
	//Сигнатура метода:
	//func (ds DaySteps) ActionInfo() (string, error)
	//Метод ничего не принимает, так как все данные содержатся в структуре DaySteps. Метод должен возвращать строку вида:
	//Количество шагов: 792.
	//Дистанция составила 0.51 км.
	//Вы сожгли 221.33 ккал.
	//Метод также возращает ошибку, при ее возникновении внутри функции.
	//Алгоритм реализации метода:
	//Вычислите дистанцию.
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	var spentCalories float64
	var err error

	if ds.TrainingType == "Ходьба" {
		spentCalories, err = spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	} else if ds.TrainingType == "Бег" {
		spentCalories, err = spentenergy.RunningSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	} else {
		spentCalories, err = spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	}
	// Вычислите количество сожжённых калорий. При возникновении ошибки верните пустую строку и ошибку.
	// Сформируйте и верните строку с информацией.
	if err != nil {
		return "", fmt.Errorf("ошибка при расчете калорий: %w", err)
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, spentCalories), nil
}
