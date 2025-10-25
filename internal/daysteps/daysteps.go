// Пакет daysteps предоставляет инструменты для сбора и анализа данных дневной активности.
// Он парсит текстовые записи о тренировках, подсчитывает общее количество шагов,
// оценочную дистанцию и затраченные калории.
package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {

	input := strings.Split(data, ",")
	if len(input) != 2 {
		return 0, time.Duration(0), errors.New("missing count of the input data")
	}

	stepCnt, err := strconv.Atoi(input[0])
	if err != nil {
		return 0, time.Duration(0), errors.New("missing type of the first parameter")
	}

	if stepCnt <= 0 {
		return 0, time.Duration(0), errors.New("missing value of the first parameter")
	}

	timeWalk, err := time.ParseDuration(input[1])
	if err != nil {
		return 0, time.Duration(0), errors.New("missing type of the second parameter")
	}

	if timeWalk <= 0 {
		return 0, time.Duration(0), errors.New("missing value of the second parameter")
	}

	return stepCnt, timeWalk, nil
}

// DayActionInfo принимает строку с параметрами активности (в формате "шаги,длительность"),
// а также значения веса и роста пользователя. Она вычисляет количество шагов,
// пройденную дистанцию в километрах и количество потраченных калорий.
func DayActionInfo(data string, weight, height float64) string {

	stepCnt, timeWalk, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	if stepCnt <= 0 {
		log.Println(err)
		return ""
	}

	distKm := float64(stepCnt) * stepLength / float64(mInKm)
	spentCal, err := spentcalories.WalkingSpentCalories(stepCnt, weight, height, timeWalk)
	if err != nil {
		log.Println(err)
		return ""
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n",
		stepCnt,
		distKm,
		spentCal,
	)
}
