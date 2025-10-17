package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	//Алгоритм реализации функции:
	// Проверить входные параметры на корректность. Если параметры некорректны,
	// вернуть 0 калорий и соответствующую ошибку.
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("incorrect Input")
	}
	// Рассчитать среднюю скорость с помощью meanSpeed().
	maenSpeed := MeanSpeed(steps, height, duration)
	// Рассчитать количество калорий. Для этого:
	// Переведите продолжительность в минуты с помощью функции из пакета time.
	// Умножьте вес пользователя на среднюю скорость и продолжительность в минутах.
	// Разделите результат на число минут в часе для получения количества потраченных калорий.
	// Умножить полученное число калорий на корректирующий коэффициент walkingCaloriesCoefficient. Соответствующая константа объявлена в пакете. Вернуть полученное значение.
	spentCalories := maenSpeed * weight * duration.Minutes() / minInH * walkingCaloriesCoefficient
	return spentCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	// Алгоритм реализации функции:
	// Проверить входные параметры на корректность.
	// Если параметры некорректны, вернуть 0 калорий и соответствующую ошибку.
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("incorrect Input")
	}

	// Рассчитать среднюю скорость с помощью meanSpeed().
	maenSpeed := MeanSpeed(steps, height, duration)
	// Рассчитать и вернуть количество калорий. Для этого:
	// Переведите продолжительность в минуты с помощью функции из пакета time.
	// Умножьте вес пользователя на среднюю скорость и продолжительность в минутах.
	// Разделите результат на число минут в часе для получения количества потраченных калорий.
	spentCalories := maenSpeed * weight * duration.Minutes() / minInH
	return spentCalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	//  - добавить проверки отрицательных шагов (должно возвращать 0)
	if steps < 0 {
		return 0
	}
	//Алгоритм реализации функции:
	// Проверить, что продолжительность duration больше 0. Если это не так, вернуть 0.
	if duration <= 0 {
		return 0
	}
	// Вычислить дистанцию с помощью Distance().
	distance := Distance(steps, height)
	// Вычислить и вернуть среднюю скорость. Для этого разделите дистанцию на продолжительность в часах.
	// Чтобы перевести продолжительность в часы, воспользуйтесь функцией из пакета time.
	return distance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	// Для вычисления дистанции:
	// рассчитайте длину шага. Для этого умножьте высоту пользователя
	// на коэффициент длины шага stepLengthCoefficient.
	// Соответствующая константа уже определена в пакете.
	// умножьте пройденное количество шагов на длину шага.
	// разделите полученное значение на число метров в километре
	// (mInKm, константа определена в пакете).
	// Обратите внимание, что целочисленную переменную steps необходимо будет привести к другому числовому типу.
	distance := height * stepLengthCoefficient * float64(steps) / mInKm
	return distance
}
