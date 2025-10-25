// Пакет spentcalories вычисляет количество сожжённых калорий
// на основе типа активности — бега или ходьбы — и характеристик тренировки.
// Используется пакетом daysteps для интеграции расчёта энергозатрат в общую статистику активности.
package spentcalories

import (
	"errors"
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

	input := strings.Split(data, ",")
	if len(input) != 3 {
		return 0, "", time.Duration(0), errors.New("missing count of the input data")
	}

	stepCnt, err := strconv.Atoi(input[0])
	if err != nil {
		return 0, "", time.Duration(0), errors.New("missing type of the first parameter")
	}

	if stepCnt <= 0 {
		return 0, "", time.Duration(0), errors.New("missing value of the first parameter")
	}

	actionType := input[1]
	if len(actionType) == 0 {
		return 0, "", time.Duration(0), errors.New("missing value of the second parameter")
	}

	timeAction, err := time.ParseDuration(input[2])
	if err != nil {
		return 0, "", time.Duration(0), errors.New("missing type of the third parameter")
	}

	if timeAction <= 0 {
		return 0, "", time.Duration(0), errors.New("missing value of the third parameter")
	}

	return stepCnt, actionType, timeAction, nil

}

func distance(steps int, height float64) float64 {
	return height * stepLengthCoefficient * float64(steps) / float64(mInKm)
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		return 0
	}

	dist := distance(steps, height)

	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {

	st, ty, du, err := parseTraining(data)
	if err != nil {
		log.Println(err)
	}

	var di, ms, ca float64

	di = distance(st, height)
	ms = meanSpeed(st, height, du)

	switch ty {
	case "Бег":
		ca, err = RunningSpentCalories(st, weight, height, du)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		ca, err = WalkingSpentCalories(st, weight, height, du)
		if err != nil {
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	return fmt.Sprintf(
		"Тип тренировки: %s\n"+
			"Длительность: %.2f ч.\n"+
			"Дистанция: %.2f км.\n"+
			"Скорость: %.2f км/ч\n"+
			"Сожгли калорий: %.2f\n",
		ty, du.Hours(), di, ms, ca,
	), nil
}

// RunningSpentCalories вычисляет количество сожжённых калорий во время бега.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("missing input parameters")
	}

	meanSpeed := meanSpeed(steps, height, duration)

	return (weight * meanSpeed * duration.Minutes()) / minInH, nil
}

// RunningSpentCalories вычисляет количество сожжённых калорий во время ходьбы.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("missing input parameters")
	}

	meanSpeed := meanSpeed(steps, height, duration)

	return (weight * meanSpeed * duration.Minutes()) / minInH * walkingCaloriesCoefficient, nil
}
