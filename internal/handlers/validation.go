package handlers

import (
	"fmt"
	"strings"
	"time"
)

const monthYearLayout = "01-2006"

func validateMonthYear(value string) error {
	_, err := time.Parse(monthYearLayout, value)
	if err != nil {
		return fmt.Errorf("date must be in MM-YYYY format")
	}

	return nil
}

func validateEndDate(startDate string, endDate *string) error {
	if err := validateMonthYear(startDate); err != nil {
		return fmt.Errorf("start_date: %w", err)
	}

	if endDate == nil || strings.TrimSpace(*endDate) == "" {
		return nil
	}

	if err := validateMonthYear(*endDate); err != nil {
		return fmt.Errorf("end_date: %w", err)
	}

	startTime, err := time.Parse(monthYearLayout, startDate)
	if err != nil {
		return fmt.Errorf("start_date: %w", err)
	}

	endTime, err := time.Parse(monthYearLayout, *endDate)
	if err != nil {
		return fmt.Errorf("end_date: %w", err)
	}

	if endTime.Before(startTime) {
		return fmt.Errorf("end_date cannot be before start_date")
	}

	return nil
}
