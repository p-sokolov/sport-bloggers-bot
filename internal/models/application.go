package models

import (
	"time"
)

type Application struct {
    TelegramID 	int64
    FIO         string
    Phone       string
    Email       string
    Subscribers string
    Topic		string
    CreatedAt 	time.Time
}