package models

import (
	"time"
)

type Tweet struct {
	ID        string
	Text      string
	CreatedAt time.Time
}

type AnalysisResult struct {
	Tweet      Tweet
	ShouldFlag bool
	Reason     string
}
