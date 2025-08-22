package valueobjects

import (
	"fmt"
	"strings"
)

type OrderID struct {
	value string
}

func NewOrderID(value string) (OrderID, error) {
	if strings.TrimSpace(value) == "" {
		return OrderID{}, fmt.Errorf("order ID nao pode ser vazio")
	}

	return OrderID{value: strings.TrimSpace(value)}, nil
}

func (o OrderID) String() string {
	return o.value
}

func (o OrderID) Value() string {
	return o.value
}

func (o OrderID) Equals(other OrderID) bool {
	return o.value == other.value
}

func (o OrderID) IsEmpty() bool {
	return o.value == ""
}
