package catalogService

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/DOBROV1K/ticketflow/catalog/internal/models"
)

var (
	ErrInvalidEventID = errors.New("ID мероприятия должен быть положительным")
	ErrInvalidHallID  = errors.New("ID зала должен быть положительным")
)

func (s *CatalogService) validateName(name string) error {
	length := utf8.RuneCountInString(strings.TrimSpace(name))
	if length == 0 || length < s.minNameLen || length > s.maxNameLen {
		return fmt.Errorf("длина названия должна быть от %d до %d символов", s.minNameLen, s.maxNameLen)
	}

	return nil
}

func (s *CatalogService) validateEvent(event *models.EventInfo) error {
	if event == nil {
		return ErrMissingData
	}

	if err := s.validateName(event.Name); err != nil {
		return err
	}

	if event.HallID <= 0 {
		return ErrInvalidHallID
	}

	if event.Price < 0 {
		return errors.New("цена не может быть отрицательной")
	}

	if !event.StartTime.After(time.Now()) {
		return errors.New("время начала мероприятия должно быть в будущем")
	}

	return nil
}

func (s *CatalogService) validateHall(hall *models.HallInfo) error {
	if hall == nil {
		return ErrMissingData
	}

	if err := s.validateName(hall.Name); err != nil {
		return err
	}

	if strings.TrimSpace(hall.Address) == "" {
		return errors.New("укажите адрес зала")
	}

	return nil
}

func validateSeats(seats []*models.SeatInfo) error {
	if len(seats) == 0 {
		return ErrMissingData
	}

	type position struct {
		hallID, row, number int64
	}

	seen := make(map[position]bool, len(seats))

	for _, seat := range seats {
		if seat == nil {
			return ErrMissingData
		}

		if seat.HallID <= 0 {
			return ErrInvalidHallID
		}

		if seat.Row <= 0 || seat.Number <= 0 {
			return errors.New("ряд и номер места должны быть положительными")
		}

		key := position{seat.HallID, seat.Row, seat.Number}
		if seen[key] {
			return fmt.Errorf("место %d в ряду %d зала %d указано дважды", seat.Number, seat.Row, seat.HallID)
		}

		seen[key] = true
	}

	return nil
}
