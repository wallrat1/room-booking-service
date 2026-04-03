package service

import "errors"

var (
	ErrInvalidRequest     = errors.New("invalid request")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrRoomNotFound       = errors.New("room not found")
	ErrSlotNotFound       = errors.New("slot not found")
	ErrBookingNotFound    = errors.New("booking not found")
	ErrSlotAlreadyTaken   = errors.New("slot already booked")
	ErrScheduleExists     = errors.New("schedule exists")
	ErrEmailExists        = errors.New("email exists")
	ErrInvalidCredentials = errors.New("invalid login or password")
)
