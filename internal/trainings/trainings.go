package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps                 int           //количество шагов, проделанных за тренировку
	TrainingType          string        //тип тренировки
	Duration              time.Duration //длительность тренировки
	personaldata.Personal               //имя, вес и рост пользователя
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return fmt.Errorf("недостаточное количество данных")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("не удалось преобразовать количество шагов: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть больше нуля")
	}
	t.Steps = steps

	t.TrainingType = parts[1]

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return fmt.Errorf("не удалось преобразовать продолжительность: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("продолжительность тренировки должна быть больше нуля")
	}
	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	distance := spentenergy.Distance(t.Steps, t.Personal.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	caloriesFuncs := map[string]func(int, float64, float64, time.Duration) (float64, error){
		"Ходьба": spentenergy.WalkingSpentCalories,
		"Бег":    spentenergy.RunningSpentCalories,
	}

	calFunc, ok := caloriesFuncs[t.TrainingType]
	if !ok {
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}

	calories, err := calFunc(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	if err != nil {
		return "", err
	}

	info := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, calories)
	return info, nil
}
