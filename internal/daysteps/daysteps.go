package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	health := strings.Split(data, ",")
	if len(health) != 2 {
		return 0, 0, fmt.Errorf("Длина слайса не равна 2")
	}

	steps, err := strconv.Atoi(health[0])
	if err != nil {
		return 0, 0, err
	}

	if steps <= 0 {
		return 0, 0, fmt.Errorf("Количество шагов не больше 0")
	}

	walkDuration, err := time.ParseDuration(health[1])
	if err != nil {
		return 0, 0, err
	}
	if walkDuration <= 0 {
		return 0, 0, fmt.Errorf("Время ходьбы не больше 0")
	}

	return steps, walkDuration, nil
}

func DayActionInfo(data string, weight, height float64) string {

	steps, healthDuration, err := parsePackage(data)
	if err != nil {
		return ""
	}
	if steps <= 0 || healthDuration <= 0 || weight <= 0 || height <= 0 {
		return ""
	}

	walkDistance := float64(steps) * stepLength
	walkDistance /= mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, healthDuration)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, walkDistance, calories)
}
