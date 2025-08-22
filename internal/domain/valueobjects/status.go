package valueobjects

import (
	"fmt"
	"strings"
)

type Status struct {
	value string
}

const (
	StatusFaturado = "FATURADO"
)

func NewStatus(value string) (Status, error) {
	trimmedValue := strings.TrimSpace(value)
	if trimmedValue == "" {
		return Status{}, fmt.Errorf("status nao pode ser vazio")
	}

	if !isValidStatus(trimmedValue) {
		return Status{}, fmt.Errorf("invalid status: %s", trimmedValue)
	}

	return Status{value: trimmedValue}, nil
}

func (s Status) String() string {
	return s.value
}

func (s Status) Value() string {
	return s.value
}

func (s Status) Equals(other Status) bool {
	return s.value == other.value
}

func (s Status) IsFaturado() bool {
	return s.value == StatusFaturado
}

func isValidStatus(status string) bool {
	validStatuses := []string{
		StatusFaturado,
	}

	for _, validStatus := range validStatuses {
		if status == validStatus {
			return true
		}
	}

	return false
}
