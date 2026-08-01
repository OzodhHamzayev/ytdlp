package report

import (
	"fmt"
	"strings"
	"time"
	"urfy-dl/stats"
)

func Print(s *stats.SafeStats, total, workers int, elapsed time.Duration) {
	succeeded, failed, totalMB, _ := s.Snapshot()

	seqEst := time.Duration(total) * elapsed // 600 seconds

	if succeeded > 0 {
		seqEst = elapsed * time.Duration(total) / time.Duration(succeeded) // 100 seconds
	}

	speedup := float64(seqEst) / float64(elapsed) // current speed

	line := strings.Repeat("=", 38)
	fmt.Println(line)

	fmt.Println("        UrfyDL Report")

	fmt.Println(line)

	fmt.Printf("Workers: %d\n", workers)
	fmt.Printf("URLs:         %d\n", total)

	fmt.Printf(
		"  Success:    %d  (%.0f%%)\n",
		succeeded, float64(succeeded)/float64(total)*100,
	)

	fmt.Printf(
		"  Failed:     %d  (%.0f%%)\n",
		failed, float64(failed)/float64(total)*100,
	)

	fmt.Printf("\nTotal size:   %.1f MB\n", totalMB)

	fmt.Printf("Total time:   %v\n", elapsed.Round(time.Millisecond))

	fmt.Printf("Sequential:  ~%v\n", seqEst.Round(time.Second))

	fmt.Printf("Speedup:      %.1fx 🚀\n", speedup)

	fmt.Println(line)
}
