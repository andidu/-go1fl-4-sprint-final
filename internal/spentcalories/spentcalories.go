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
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

var IncorrectDataFormatError = errors.New("Incorrect data format")
var NonPositiveStepsCountError = errors.New("Non positive steps count")
var NonPositiveDurationError = errors.New("Non positive duration")
var NonPositiveWeightError = errors.New("Non positive weight")
var NonPositiveHeightError = errors.New("Non positive height")
var UnrecognizedActivitiesError = errors.New("Unrecognized activity (неизвестный тип тренировки)")
var IncorrectDistanceError = errors.New("Incorrect distance")

// Parses provided data string into steps count, activity type and its duration.
func parseTraining(data string) (int, string, time.Duration, error) {
	var internalData = strings.Split(data, ",")
	if len(internalData) != 3 {
		return 0, "", time.Duration(0), IncorrectDataFormatError
	}

	var steps, errorSteps = strconv.Atoi(internalData[0])
	if errorSteps != nil {
		return 0, "", time.Duration(0), errorSteps
	}
	if steps <= 0 {
		return 0, "", time.Duration(0), NonPositiveStepsCountError
	}

	var duration, durationSteps = time.ParseDuration(internalData[2])
	if durationSteps != nil {
		return 0, "", time.Duration(0), durationSteps
	}
	if duration.Nanoseconds() <= 0 {
		return 0, "", time.Duration(0), NonPositiveDurationError
	}

	return steps, internalData[1], duration, nil
}

func distance(steps int, height float64) float64 {
	return height * stepLengthCoefficient * float64(steps) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration.Nanoseconds() <= 0 {
		return 0.0
	}
	var distance = distance(steps, height)
	return distance / duration.Hours()
}

// Returns build string containing activity type, duration, distance and speed and burned calories count.
func TrainingInfo(data string, weight, height float64) (string, error) {
	var steps, activity, duration, error = parseTraining(data)
	if error != nil {
		fmt.Println(error)
		return "", error
	}

	var calories, dist, speed float64

	switch activity {
	case "Бег":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		var c, caloriesError = RunningSpentCalories(steps, weight, height, duration)
		if caloriesError != nil {
			log.Println(caloriesError)
			return "", caloriesError
		}
		calories = c
	case "Ходьба":
		dist = distance(steps, height)
		speed = meanSpeed(steps, height, duration)
		var c, caloriesError = WalkingSpentCalories(steps, weight, height, duration)
		if caloriesError != nil {
			log.Println(caloriesError)
			return "", caloriesError
		}
		calories = c
	default:
		fmt.Println("Unrecognized activity")
		return "", UnrecognizedActivitiesError
	}

	if dist <= 0.0 {
		return "", IncorrectDistanceError
	}

	if duration.Nanoseconds() < 0 {
		// This check is here for safekeeping: we should never need this check since parseTraining should return error if duration is < 0.
		return "", NonPositiveDurationError
	}
	var durationHoues = duration.Hours()

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, durationHoues, dist, speed, calories), nil
}

// Returns burned calories count for running
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if duration.Nanoseconds() <= 0 {
		return 0.0, NonPositiveDurationError
	}
	if steps <= 0 {
		return 0.0, NonPositiveStepsCountError
	}
	if weight <= 0.0 {
		return 0.0, NonPositiveWeightError
	}
	if height <= 0.0 {
		return 0.0, NonPositiveHeightError
	}

	var speed = meanSpeed(steps, height, duration)
	var minutes = duration.Minutes()
	return weight * speed * minutes / minInH, nil
}

// Returns burned calories count for walking
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if duration.Nanoseconds() <= 0 {
		return 0.0, NonPositiveDurationError
	}
	if steps <= 0 {
		return 0.0, NonPositiveStepsCountError
	}
	if weight <= 0.0 {
		return 0.0, NonPositiveWeightError
	}
	if height <= 0.0 {
		return 0.0, NonPositiveHeightError
	}

	var speed = meanSpeed(steps, height, duration)
	var minutes = duration.Minutes()
	return weight * speed * minutes * walkingCaloriesCoefficient / minInH, nil
}
