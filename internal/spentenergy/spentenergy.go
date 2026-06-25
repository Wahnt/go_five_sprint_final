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

// WalkingSpentCalories возвращает количество потраченных калорий при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("invalid input: duration=%v, steps=%d, height=%f", duration, steps, height)
	}
	speed := MeanSpeed(steps, height, duration)
	calories := weight * duration.Minutes() * speed / minInH * walkingCaloriesCoefficient
	return calories, nil
}

// RunningSpentCalories возвращает количество потраченных калорий при бегае
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, fmt.Errorf("invalid input: duration=%v, steps=%d, height=%f", duration, steps, height)
	}
	speed := MeanSpeed(steps, height, duration)
	calories := weight * duration.Minutes() * speed / minInH
	return calories, nil
}

// MeanSpeed возвращает среднюю скорость движения в км/ч.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps <= 0 || height <= 0 {
		return 0
	}
	speed := Distance(steps, height) / duration.Hours()
	return speed
}

// Distance возвращает дистанцию в километрах.
func Distance(steps int, height float64) float64 {
	if steps <= 0 || height <= 0 {
		return 0
	}
	return height * stepLengthCoefficient * float64(steps) / mInKm
}
