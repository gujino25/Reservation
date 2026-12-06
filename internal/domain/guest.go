package domain

import (
	"strings"
	"time"
)

type Guest struct {
	ID        int64
	Name      string
	Phone     string
	CreatedAt time.Time
}

func NewGuest(name, phone string) Guest {
	return Guest{
		Name:      name,
		Phone:     phone,
		CreatedAt: time.Now(),
	}
}

func BuildGuest(name, phone string, now time.Time) (Guest, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return Guest{}, ErrNameInvalid
	}
	p, err := NormalizePhone(phone)
	if err != nil {
		return Guest{}, err
	}
	return Guest{Name: name, Phone: p, CreatedAt: now}, nil
}
