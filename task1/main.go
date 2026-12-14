package main

import (
	"fmt"
)

const MinYear, MaxYear = 1900, 2100

func IsLeap(y int) bool {
	return y%400 == 0 || (y%4 == 0 && y%100 != 0)
}

func DaysInMonth(y, m int) (int, error) {
	if y < MinYear || y > MaxYear {
		return 0, fmt.Errorf("year %d out of range %d-%d", y, MinYear, MaxYear)
	}

	switch m {
	case 1, 3, 5, 7, 8, 10, 12:
		return 31, nil
	case 4, 6, 9, 11:
		return 30, nil
	case 2:
		if IsLeap(y) {
			return 29, nil
		}
		return 28, nil
	default:
		return 0, fmt.Errorf("month %d out of range 1-12", m)
	}
}

func validate(y, m, d int) error {
	days, err := DaysInMonth(y, m)
	if err != nil {
		return err
	}
	if d < 1 || d > days {
		return fmt.Errorf("invalid date %04d-%02d-%02d", y, m, d)
	}
	return nil
}

func DayOfYear(y, m, d int) (int, error) {
	if err := validate(y, m, d); err != nil {
		return 0, err
	}

	total := d

	for month := 1; month < m; month++ {
		days, _ := DaysInMonth(y, month)
		total += days
	}
	return total, nil
}

func AddDays(y, m, d, n int) (int, int, int, error) {
	if err := validate(y, m, d); err != nil {
		return 0, 0, 0, err
	}
	if n < 0 {
		return 0, 0, 0, fmt.Errorf("n must not be negative")
	}
	for n > 0 {
		days, err := DaysInMonth(y, m)
		if err != nil {
			return 0, 0, 0, err
		}

		if n <= days-d {
			d += n
			break
		}

		n -= days - d + 1
		d = 1
		m++

		if m == 13 {
			m = 1
			y++
		}
	}
	return y, m, d, validate(y, m, d)
}

func Weekday(y, m, d int) (string, error) {
	day, err := DayOfYear(y, m, d)
	if err != nil {
		return "", err
	}
	elapsed := day - 1

	for year := MinYear; year < y; year++ {
		elapsed += 365

		if IsLeap(year) {
			elapsed++
		}
	}

	names := []string{
		"Monday",
		"Tuesday",
		"Wednesday",
		"Thursday",
		"Friday",
		"Saturday",
		"Sunday",
	}
	return names[elapsed%7], nil
}

func show(label string, value interface{}, err error) {
	if err != nil {
		fmt.Printf("%s: %v\n", label, err)
		return
	}

	fmt.Printf("%s = %v\n", label, value)
}

func main() {
	day, err := DayOfYear(2026, 9, 1)
	show("DayOfYear(2026-09-01)", day, err)

	day, err = DayOfYear(2024, 12, 31)
	show("DayOfYear(2024-12-31)", day, err)

	day, err = DayOfYear(2026, 2, 29)
	show("DayOfYear(2026-02-29)", day, err)

	y, m, d, err := AddDays(2026, 12, 25, 10)
	show("AddDays(2026-12-25, 10)", fmt.Sprintf("%04d-%02d-%02d", y, m, d), err)

	y, m, d, err = AddDays(2024, 2, 28, 1)
	show("AddDays(2024-02-28, 1)", fmt.Sprintf("%04d-%02d-%02d", y, m, d), err)

	y, m, d, err = AddDays(2026, 1, 31, 365)
	show("AddDays(2026-01-31, 365)", fmt.Sprintf("%04d-%02d-%02d", y, m, d), err)

	y, m, d, err = AddDays(2026, 1, 1, -1)
	show("AddDays(2026-01-01, -1)", fmt.Sprintf("%04d-%02d-%02d", y, m, d), err)

	// Weekday
	name, err := Weekday(2000, 1, 1)
	show("Weekday(2000-01-01)", name, err)

	name, err = Weekday(2026, 9, 1)
	show("Weekday(2026-09-01)", name, err)

	name, err = Weekday(2026, 12, 13)
	show("Weekday(2026-12-13)", name, err)

	name, err = Weekday(1899, 12, 31)
	show("Weekday(1899-12-31)", name, err)
}
