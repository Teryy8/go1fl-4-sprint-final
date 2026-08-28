package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	train := strings.Split(data, ",")

	if len(train) != 3 {
		return 0, "", 0, fmt.Errorf("Длина салйса не равна 3")
	}
	steps, err := strconv.Atoi(train[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, fmt.Errorf("Шаги не больше 0")
	}

	trainDuration, err := time.ParseDuration(train[2])
	if err != nil {
		return 0, "", 0, err
	}
	if trainDuration <= 0 {
		return 0, "", 0, fmt.Errorf("Промежуток времени не больше 0")
	}

	return steps, train[1], trainDuration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient

	dist := float64(steps) * stepLength / mInKm
	return dist
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	dist := distance(steps, height)
	return dist / duration.Hours()

}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, train, durationTrain, err := parseTraining(data)

	if err != nil {
		log.Println(err)
		return "", err
	}

	dist := distance(steps, height)
	speed := meanSpeed(steps, height, durationTrain)
	var cal float64 = 0.0

	switch train {
	case "Ходьба":
		cal, err = WalkingSpentCalories(steps, weight, height, durationTrain)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Бег":
		cal, err = RunningSpentCalories(steps, weight, height, durationTrain)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", train, durationTrain.Hours(), dist, speed, cal), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("Входные параметры RunningSpentCalories некорректны")
	}
	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * speed * durationInMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("Входные параметры RunningSpentCalories некорректны")
	}
	speed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	res := (weight * speed * durationInMinutes) / minInH

	return res * walkingCaloriesCoefficient, nil
}
