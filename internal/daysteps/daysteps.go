package daysteps

import (
	"errors"
	"fmt"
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

func (ds *DaySteps) Parse(datastring string) error {

	s := strings.Split(datastring, ",")

	if len(s) != 2 {
		return errors.New("неверный формат данных: ожидается 2 элемента")
	}

	stepsStr := s[0]

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return fmt.Errorf("ошибка парсинга шагов: %w", err)
	}

	if steps <= 0 {
		return errors.New("количество шагов должно быть больше нуля")
	}

	durationStr := s[1]

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return fmt.Errorf("ошибка парсинга длительности: %w", err)
	}

	if duration <= 0 {
		return errors.New("длительность должна быть больше нуля")
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil

}

func (ds DaySteps) ActionInfo() (string, error) {

	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	str := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		dist,
		calories)

	return str, nil
}