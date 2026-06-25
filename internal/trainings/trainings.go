package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse парсит строку данных и заполняет поля структуры Training
func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("invalid data string: %s\n %w", datastring, err)
	}
	t.Steps, err = strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid steps: %s\n %w", parts[0], err)
	}
	if t.Steps <= 0 {
		return fmt.Errorf("invalid steps: %d", t.Steps)
	}
	t.TrainingType = parts[1]
	if t.TrainingType == "" {
		return fmt.Errorf("invalid training type: %s", parts[1])
	}
	t.Duration, err = time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("invalid duration: %s\n %w", parts[2], err)
	}
	if t.Duration <= 0 {
		return fmt.Errorf("invalid duration: %s", parts[2])
	}
	return nil
}

// ActionInfo возвращает информацию о действии тренировки
func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	switch t.TrainingType {
	case "Ходьба":
		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", errors.New("WalkingSpentCalories: Invalid input")
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, speed, calories), nil
	case "Бег":
		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", errors.New("RunningSpentCalories: Invalid input")
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, speed, calories), nil
	}
	return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
}
