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

func (t *Training) Parse(datastring string) (err error) {

	slice := strings.Split(datastring, ",")

	if len(slice) != 3 {
		return errors.New("error, incorrect entered data")
	}

	a1, a2, a3 := slice[0], slice[1], slice[2]

	steps, err := strconv.Atoi(a1)
	if err != nil {
		return errors.New("error converting steps")
	}
	if steps <= 0 {
		return errors.New("error, incorrect number of steps")
	}
	t.Steps = steps

	trainingtype := a2
	t.TrainingType = trainingtype

	duration, err := time.ParseDuration(a3)
	if err != nil {
		return errors.New("error converting duration")
	}
	if duration <= 0 {
		return errors.New("error, incorrect duration amount")
	}
	t.Duration = duration
	return nil

}

func (t Training) ActionInfo() (string, error) {

	distance := spentenergy.Distance(t.Steps, t.Height)
	meanspeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var ccal float64
	var err error
	if t.TrainingType == "Ходьба" {
		ccal, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	} else if t.TrainingType == "Бег" {
		ccal, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	} else {
		return "", errors.New("ошибка, неизвестный тип тренировки")
	}
	hours := t.Duration.Hours()
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, hours, distance, meanspeed, ccal), nil
}
