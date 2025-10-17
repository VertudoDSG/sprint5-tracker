package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	//Создайте экспортируемую структуру Training, которая содержит следующие поля:
	// Steps int — количество шагов, проделанных за тренировку.
	// TrainingType string — тип тренировки(бег или ходьба).
	// Duration time.Duration — длительность тренировки.
	// personaldata.Personal — встроенная структура Personal из пакета personaldata, у которой есть метод Print().
	// Получается, в эту структуру вы добавили данные о росте, весе и имени пользователя,
	// когда встроили структуру personaldata.Personal. К тому же теперь у вас есть и метод Print(),
	// который выводит эту информацию.
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// Алгоритм реализации метода:
	// Разделить строку datastring на слайс строк.
	// Проверить, чтобы длина слайса была равна 3, так как в строке данных у нас количество шагов,
	// вид активности и продолжительность.
	parsedData := strings.Split(datastring, ",")
	if len(parsedData) != 3 {
		return fmt.Errorf("неверный ввод, ожидается 3 значения и пришло %d", len(parsedData))
	}

	// Преобразовать первый элемент слайса (количество шагов) в тип int. Обработать возможные ошибки.
	// При возникновении ошибки вернуть её из метода. Сохранить полученное значение в соответствующем поле структуры Training.
	steps, err := strconv.Atoi(parsedData[0])
	if err != nil {
		return fmt.Errorf("ошибка при парсинге шагов: %w", err)
	}
	t.Steps = steps
	if t.Steps <= 0 {
		return fmt.Errorf("ошибка: количество шагов должно быть больше 0")
	}

	// Сохранить значение типа тренировки в соответствующем поле структуры Training.
	t.TrainingType = parsedData[1]

	// Преобразовать третий элемент слайса в time.Duration.
	// В пакете time есть метод для парсинга строки в time.Duration. Обработать возможные ошибки.
	// При их возникновении вернуть ошибку, в противном случае сохранить полученное значение в соответствующем поле структуры Training.
	duration, err := time.ParseDuration(parsedData[2])
	if err != nil {
		return fmt.Errorf("ошибка парсинга продолжительности: %w", err)
	}
	t.Duration = duration
	if t.Duration <= 0 {
		return fmt.Errorf("ошибка: продолжительность должна быть больше 0")
	}

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO:
	// - возвращать ошибку и строку
	// - описать сообщения об ошибках

	//Алгоритм реализации метода:
	// Вычислить дистанцию, используя функцию из пакета spentenergy.
	distance := spentenergy.Distance(t.Steps, t.Height)
	// Вычислить среднюю скорость, используя функцию из пакета spentenergy.
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	// Проверить, какой вид тренировки содержится в структуре Training.
	// Для каждого из видов тренировок рассчитать калории, используя функцию из пакета spentenergy.
	var spentCalories float64
	var err error

	if t.TrainingType == "Ходьба" {
		spentCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	} else if t.TrainingType == "Бег" {
		spentCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	} else {
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}

	if err != nil {
		return "", fmt.Errorf("ошибка подсчета калорий для %s: %w", t.TrainingType, err)
	}
	//Сформируйте и верните строку, образец которой был выше.
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		spentCalories), nil
	//Если был передан неизвестный тип тренировки, верните ошибку с текстом неизвестный тип тренировки.

}
