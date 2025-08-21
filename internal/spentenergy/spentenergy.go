package spentenergy

import (
	"errors"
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
	if steps <= 0 {
		return 0, errors.New("error, incorrect number of steps")
	}
	if weight <= 0 {
		return 0, errors.New("error, incorrect user weight")
	}
	if height <= 0 {
		return 0, errors.New("error, incorrect user height")
	}
	if duration <= 0 {
		return 0, errors.New("error, incorrect running duration")
	}
	meanspeed := MeanSpeed(steps, height, duration)
	minutes := duration.Minutes()

	return float64((weight * meanspeed * minutes) / minInH * walkingCaloriesCoefficient), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("error, incorrect number of steps")
	}
	if weight <= 0 {
		return 0, errors.New("error, incorrect user weight")
	}
	if height <= 0 {
		return 0, errors.New("error, incorrect user height")
	}
	if duration <= 0 {
		return 0, errors.New("error, incorrect running duration")
	}
	meanspeed := MeanSpeed(steps, height, duration)

	minutes := duration.Minutes()
	return float64(weight*meanspeed*minutes) / minInH, nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	hours := duration.Hours()

	return float64(distance / hours)

}

func Distance(steps int, height float64) float64 {
	length := height * stepLengthCoefficient
	return (length * float64(steps)) / mInKm
}
