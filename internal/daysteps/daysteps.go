package daysteps

import (
	"fmt"
	"go5sprint/internal/apperrors"
	"go5sprint/internal/personaldata"
	"go5sprint/internal/spentenergy"
	"strconv"
	"strings"
	"time"
)

type DaySteps struct {
	personaldata.Personal
	Steps    int
	Duration time.Duration
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	dataSlice := strings.Split(datastring, ",")

	if len(dataSlice) != 2 {
		return apperrors.ErrInvalidArgumentCount
	}

	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return fmt.Errorf("invalid steps format: %w", err)
	}

	if steps <= 0 {
		return apperrors.ErrZeroSteps
	}

	totalTime, err := time.ParseDuration(dataSlice[1])
	if err != nil {
		return fmt.Errorf("invalid time format: %w", err)
	}
	if totalTime <= 0 {
		return apperrors.ErrZeroDuration
	}

	ds.Steps = steps
	ds.Duration = totalTime

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 {
		return "", apperrors.ErrZeroSteps
	}

	pathKilometers := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := ""

	result += fmt.Sprintf("Количество шагов: %v.\n", ds.Steps)
	result += fmt.Sprintf("Дистанция составила %.2f км.\n", pathKilometers)
	result += fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)

	return result, nil
}
