package daysteps

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Регулярное выражение для проверки формата строки.
var validFormat = regexp.MustCompile(`^\+?\d+,[0-9a-zA-Z.]+$`)

// Parse парсит строку в структуру DaySteps.
func (ds *DaySteps) Parse(datastring string) (err error) {
	if !validFormat.MatchString(datastring) {
		return fmt.Errorf("invalid format: %s", datastring)
	}
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("invalid format: %s", datastring)
	}
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("invalid format: %s", datastring)
	}
	if steps <= 0 {
		return fmt.Errorf("invalid format: %s", datastring)
	}
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("invalid format: %s", datastring)
	}
	if duration <= 0 {
		return fmt.Errorf("invalid format: %s", datastring)
	}
	ds.Steps = steps
	ds.Duration = duration
	return nil
}

// ActionInfo возвращает информацию об активности.
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Height, ds.Personal.Weight, ds.Duration)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
