package main

import "fmt"

const MinYear, MaxYear = 1900, 2100

func IsLeap(y int) bool {
	return y%4 == 0 && y%100 != 0 || y%400 == 0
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
	}

	return 0, fmt.Errorf("invalid month %d", m)
}

func checkDate(y, m, d int) error {
	if y < MinYear || y > MaxYear {
		return fmt.Errorf("year %d out of range %d-%d", y, MinYear, MaxYear)
	}

	days, err := DaysInMonth(y, m)
	if err != nil || d < 1 || d > days {
		return fmt.Errorf("invalid date %04d-%02d-%02d", y, m, d)
	}

	return nil
}

func DayOfYear(y, m, d int) (int, error) {
	err := checkDate(y, m, d)
	if err != nil {
		return 0, err
	}

	total := d
	for month := 1; month < m; month++ {
		days, err := DaysInMonth(y, month)
		if err != nil {
			return 0, err
		}
		total += days
	}

	return total, nil
}

func AddDays(y, m, d, n int) (int, int, int, error) {
	err := checkDate(y, m, d)
	if err != nil {
		return 0, 0, 0, err
	}
	if n < 0 {
		return 0, 0, 0, fmt.Errorf("n must not be negative")
	}

	for i := 0; i < n; i++ {
		days, err := DaysInMonth(y, m)
		if err != nil {
			return 0, 0, 0, err
		}

		d++
		if d > days {
			d = 1
			m++
		}
		if m > 12 {
			m = 1
			y++
		}
	}

	err = checkDate(y, m, d)
	if err != nil {
		return 0, 0, 0, err
	}

	return y, m, d, nil
}

func Weekday(y, m, d int) (string, error) {
	days, err := DayOfYear(y, m, d)
	if err != nil {
		return "", err
	}

	for year := MinYear; year < y; year++ {
		if IsLeap(year) {
			days += 366
		} else {
			days += 365
		}
	}

	names := []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}
	return names[days%7], nil
}

func printDayOfYear(y, m, d int) {
	day, err := DayOfYear(y, m, d)
	if err != nil {
		fmt.Printf("DayOfYear(%04d-%02d-%02d): %v\n", y, m, d, err)
	} else {
		fmt.Printf("DayOfYear(%04d-%02d-%02d) = %d\n", y, m, d, day)
	}
}

func printAddDays(y, m, d, n int) {
	y2, m2, d2, err := AddDays(y, m, d, n)
	if err != nil {
		fmt.Printf("AddDays(%04d-%02d-%02d, %d): %v\n", y, m, d, n, err)
	} else {
		fmt.Printf("AddDays(%04d-%02d-%02d, %d) = %04d-%02d-%02d\n", y, m, d, n, y2, m2, d2)
	}
}

func printWeekday(y, m, d int) {
	name, err := Weekday(y, m, d)
	if err != nil {
		fmt.Printf("Weekday(%04d-%02d-%02d): %v\n", y, m, d, err)
	} else {
		fmt.Printf("Weekday(%04d-%02d-%02d) = %s\n", y, m, d, name)
	}
}

func main() {
	printDayOfYear(2026, 9, 1)
	printDayOfYear(2024, 12, 31)
	printDayOfYear(2026, 2, 29)
	printAddDays(2026, 12, 25, 10)
	printAddDays(2024, 2, 28, 1)
	printAddDays(2026, 1, 31, 365)
	printAddDays(2026, 1, 1, -1)
	printWeekday(2000, 1, 1)
	printWeekday(2026, 9, 1)
	printWeekday(2026, 12, 13)
	printWeekday(1899, 12, 31)
}
