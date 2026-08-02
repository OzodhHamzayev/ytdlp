package main

import (
	"fmt"
	"os"
	"sync"
	"time"
	"urfy-dl/queue"
	"urfy-dl/report"
	"urfy-dl/stats"
	"urfy-dl/ytdlp"
)

const (
	NumWorkers = 5
	OutputDir  = "/home/ho/Desktop/urfy-dl/downloads"
)

func worker(id int, jobs <-chan queue.Job, results chan<- queue.Result, dl ytdlp.Downloader, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		fmt.Printf("[W%d] -> %s\n", id, job.URL)

		start := time.Now()

		progress := func(pct float64) {
			bars := int(pct / 5)

			fmt.Printf("\r[W%d] %s%s %.0F%%",
				id,
				string(make([]byte, bars*3)),
				string(make([]byte, (20-bars)*3)),
				pct,
			)
		}

		title, sizeMB, err := dl.Download(job.URL, job.OutputDir, progress)

		fmt.Println()

		dur := time.Since(start)

		if err != nil {
			fmt.Printf("[W%d] ✗  %-40s ERROR: %v\n", id, job.URL, err)
		} else {
			fmt.Printf("[W%d] ✓  %-35s  %.1f MB  %v\n", id, title, sizeMB, dur.Round(time.Millisecond))
		}

		results <- queue.Result{
			Job:      job,
			Title:    title,
			SizeMB:   sizeMB,
			Duration: dur,
			Success:  err == nil,
			Err:      err,
			WorkerID: id,
		}
	}
}

func main() {
	err := os.MkdirAll(OutputDir, 0755)
	if err != nil {
		os.Exit(1)
	}

	urls := []string{
		"https://www.youtube.com/watch?v=446E-r0rXHI",
		"https://www.youtube.com/watch?v=TK4N5W22Gts",
		"https://www.youtube.com/watch?v=MvsAesQ-4zA",
	}

	jobs := []queue.Job{}

	for _, u := range urls {
		jobs = append(jobs, queue.Job{URL: u, OutputDir: OutputDir})
	}

	
	fmt.Printf("UrfyDL v1.0 -- %d workers, %d videos\n\n", NumWorkers, len(jobs))

	jobCh := make(chan queue.Job, 0)
	resultCh := make(chan queue.Result,0)
	dl := ytdlp.New()
	var wg sync.WaitGroup

	for i := 1; i <= NumWorkers; i++ {
		wg.Add(1)
		go worker(i, jobCh, resultCh, dl, &wg)
	}

	start := time.Now()

	for _, j := range jobs {
		jobCh <- j
	}

	
	close(jobCh)

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	s := stats.New()

	for r := range resultCh {
		if r.Success {
			s.RecordSuccess(r.SizeMB, r.Duration)
		} else {
			s.RecordFailure()
		}
	}

	
	fmt.Println()


	report.Print(s, len(jobs), NumWorkers, time.Since(start))
}
