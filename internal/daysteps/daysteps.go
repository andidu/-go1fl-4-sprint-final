package daysteps

import (
	"errors"
	"strconv"
	"strings"
	"time"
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

	var duration, durationSteps = time.ParseDuration(internalData[1])
	if durationSteps != nil {
		return 0, time.Duration(0), errorSteps
	}
	if duration.Nanoseconds() <= 0 {
		return 0, time.Duration(0), NonPositiveDurationError
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
}
