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

var IncorrectDataFormatError = errors.New("Incorrect data format")
var NonPositiveStepsCountError = errors.New("Non positive steps count")
var NonPositiveDurationError = errors.New("Non positive duration")

// Parses string containing number of steps and duration and returns those values.
func parsePackage(data string) (int, time.Duration, error) {
	var internalData = strings.Split(data, ",")
	if len(internalData) != 2 {
		return 0, time.Duration(0), IncorrectDataFormatError
	}

	var steps, errorSteps = strconv.Atoi(internalData[0])
	if errorSteps != nil {
		return 0, time.Duration(0), errorSteps
	}
	if steps <= 0 {
		return 0, time.Duration(0), NonPositiveStepsCountError
	}

	var duration, durationError = time.ParseDuration(internalData[1])
	if durationError != nil {
		return 0, time.Duration(0), durationError
	}
	if duration.Nanoseconds() <= 0 {
		return 0, time.Duration(0), NonPositiveDurationError
	}

	return steps, duration, nil
}

// Returns data containing steps count, walked distance and burned calories count.
func DayActionInfo(data string, weight, height float64) string {
	var steps, duration, parsingError = parsePackage(data)
	if parsingError != nil {
		log.Println(parsingError)
		return ""
	}
	if steps <= 0 {
		log.Println(NonPositiveStepsCountError)
		return ""
	}
	var walkLengthKM = float64(steps) * stepLength / mInKm
	var caloriesCount, caloriesCalculationError = spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if caloriesCalculationError != nil {
		log.Println(caloriesCalculationError)
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, walkLengthKM, caloriesCount)
}
