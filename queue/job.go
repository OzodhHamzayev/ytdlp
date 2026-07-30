package queue

import "time"

type Job struct {
	URL       string
	OutputDir string
}

type Result struct {
	Job      Job
	Title    string
	SizeMB   float64
	Duration time.Duration
	Success  bool
	Err      error
	WorkerID int
}
