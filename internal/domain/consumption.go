package domain

import "time"

type Consumption struct {
	MeterID            int
	ReadingDate        time.Time
	Active             float64
	ReactiveInductive  float64
	ReactiveCapacitive float64
	Exported           float64
}