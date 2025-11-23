package domain

import (
	"errors"
	"time"
)

type Ride struct {
	PassengerID          string `json:"passenger_id"`
	PickupLatitude       string `json:"pickup_latitude"`
	PickupLongitude      string `json:"pickup_longitude"`
	PickupAddress        string `json:"pickup_address"`
	DestinationLatitude  string `json:"destination_latitude"`
	DestinationLongitude string `json:"destination_longitude"`
	DestinationAddress   string `json:"destination_address"`
	RideType             string `json:"ride_type"`
}

type RideResponse struct {
	RideId                   string  `json:"ride_id"`
	RideNumber               string  `json:"ride_number"`
	Status                   string  `json:"status"`
	EstimatedFare            float64 `json:"estimated_fare"`
	EstimatedDurationMinutes int     `json:"estimated_duration_minutes"`
	EstimatedDistance        float64 `json:"estimated_distance_km"`
}

type RideCancel struct {
	Reason string `json:"reason"`
}

type RideCancelResponse struct {
	RideID      string    `json:"ride_id"`
	Status      string    `json:"status"`
	CancelledAt time.Time `json:"cancelled_at"`
	Message     string    `json:"message"`
}

/* Message to ride topic */
type PickupLocation struct {
	Latitude  string  `json:"lat"`
	Longitude float64 `json:"lng"`
	Address   string  `json:"address"`
}

type DestinationLocation struct {
	Latitude  string  `json:"lat"`
	Longitude float64 `json:"lng"`
	Address   string  `json:"address"`
}

type RideTopic struct {
	RideID              string              `json:"ride_id"`
	RideNumber          string              `json:"ride_number"`
	PickupLocation      PickupLocation      `json:"pickup_location"`
	DestinationLocation DestinationLocation `json:"destination_location"`
	RideType            string              `json:"ride_type"`
	EstimatedFare       float64             `json:"estimated_fare"`
	MaxDistanceKm       float64             `json:"max_distance_km"`
	TimeoutSeconds      int                 `json:"timeout_seconds"`
	CorrelationID       string              `json:"correlation_id"`
}

/* Message to passenger */
type Vehicle struct {
	Make  string `json:"make"`
	Mode1 string `json:"mode1"`
	Color string `json:"color"`
	Plate string `json:"plate"`
}

type DriverInfo struct {
	DriverID string  `json:"driver_id"`
	Name     string  `json:"name"`
	Rating   float64 `json:"rating"`
	Vehicle  Vehicle `json:"vehicle"`
}

type MessageToPassenger struct {
	Type          string     `json:"type"`
	RideID        string     `json:"ride_id"`
	RideNumber    string     `json:"ride_number"`
	Status        string     `json:"status"`
	DriverInfo    DriverInfo `json:"driver_info"`
	CorrelationID string     `json:"correlation_id"`
}

type StatusUpdate struct {
	RideID        string    `json:"ride_id"`
	Status        string    `json:"status"`
	Timestamp     time.Time `json:"timestamp"`
	DriverID      string    `json:"driver_id"`
	CorrelationID string    `json:"correlation_id"`
}

/* Message to passenger */
type DriverLocation struct {
	Latitude  string  `json:"lat"`
	Longitude float64 `json:"lng"`
}

type MessageToPassenger1 struct {
	Type               string         `json:"type"`
	RideID             string         `json:"ride_id"`
	DriverLocation     DriverLocation `json:"driver_location"`
	EstimatedArrival   time.Time      `json:"estimated_arrival"`
	DistanceToPickupKm float64        `json:"distance_to_pickup_km"`
}

var (
	ErrorBadRequest     = errors.New("Incorrect input")
	InternalServerError = errors.New("Internal Server Error")
)
