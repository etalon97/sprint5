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

func (ds *DaySteps) Parse(datastring string) (err error) {

	slice := strings.Split(datastring, ",")

	if len(slice) != 2 {
		return errors.New("error, incorrect entered data")
	}

	a1, a2 := slice[0], slice[1]

	steps, err := strconv.Atoi(a1)
	if err != nil {
		return errors.New("error converting steps")
	}
	if steps <= 0 {
		return errors.New("error, incorrect number of steps")
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(a2)
	if err != nil {
		return errors.New("error converting duration")
	}
	if duration <= 0 {
		return errors.New("error, incorrect duration amount")
	}
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	ccal, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distance, ccal), nil
}
