package domain

import (
	"strings"
	"time"
)

type Restaurant struct {
	ID        int64
	Name      string
	Address   string
	CreatedAt time.Time
}

func NewRestaurant(name, address string) Restaurant {

	return Restaurant{
		Name:      name,
		Address:   address,
		CreatedAt: time.Now(),
	}
}

func BuildRestaurant(name, address string, now time.Time) (Restaurant, error) {
	name, address = strings.TrimSpace(name), strings.TrimSpace(address)
	if name == "" {
		return Restaurant{}, ErrNameInvalid
	}
	if address == "" {
		return Restaurant{}, ErrAddressInvalid
	}
	return Restaurant{Name: name, Address: address, CreatedAt: now}, nil
}
