package daysteps

import (
	"errors"
	"fmt"
	"log"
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
	parts := strings.Split(data, ",")
	if len(parts) != 2 {
		return 0, 0, errors.New("неверный формат — неправильное количество параметров")
	}

	stepsStr, durationStr := parts[0], parts[1]

	// Проверяем, есть ли пробелы в исходной строке шагов
	if stepsStr != strings.TrimSpace(stepsStr) {
		return 0, 0, errors.New("неверные шаги — пробелы в начале или конце")
	}

	// Убираем пробелы (на всякий случай, хотя выше уже проверили)
	stepsStr = strings.TrimSpace(stepsStr)

	if stepsStr == "" {
		return 0, 0, errors.New("пустое значение шагов")
	}

	steps, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, 0, errors.New("неверные шаги — не числовое значение")
	}
	if steps <= 0 {
		return 0, 0, errors.New("количество шагов должно быть больше 0")
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, 0, errors.New("неверный формат продолжительности")
	}
	if duration <= 0 {
		return 0, 0, errors.New("продолжительность должна быть больше 0")
	}

	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	if steps <= 0 {
		return ""
	}

	distanceMeters := float64(steps) * stepLength
	distanceKm := distanceMeters / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distanceKm, calories)
}
