package ytdlp

import (
	"regexp"
	"strconv"
	"strings"
)

var (

	// [download]  45.2% of   12.34MiB at    1.23MiB/s
	progressRe = regexp.MustCompile(`\[download\]\s+([\d.]+)%\s+of\s+([\d.]+)(\w+)`)

	// Destination: filename.mp4

	destRe = regexp.MustCompile(`Destination: (.+)`)

	// [youtube] Extracting URL: ...

	// [youtube] abc: Downloading webpage

	titleRe = regexp.MustCompile(`\[info\] (.+): Downloading`)

	// ERROR: ...

	errorRe = regexp.MustCompile(`ERROR: (.+)`)
)

func ParseProgress(line string) (percent float64, ok bool) {
	matches := progressRe.FindStringSubmatch(line)

	if len(matches) < 2 {
		return 0, false
	}

	p, err := strconv.ParseFloat(matches[1], 64)

	if err != nil {
		return 0, false
	}

	return p, true
}

func ParseSize(line string) (sizeMB float64, ok bool) {
	matches := progressRe.FindStringSubmatch(line)

	if len(matches) < 4 {
		return 0, false
	}

	size, err := strconv.ParseFloat(matches[2], 64) // 47.5

	if err != nil {
		return 0, false
	}

	unit := strings.ToLower(matches[3]) // mib

	switch {
	case strings.HasPrefix(unit, "mib") || strings.HasPrefix(unit, "mb"):
		return size, true
	case strings.HasPrefix(unit, "gb") || strings.HasPrefix(unit, "gib"):
		return size * 1024, true
	case strings.HasPrefix(unit, "kb") || strings.HasPrefix(unit, "kib"):
		return size / 1024, true
	}

	return size, true
}

func ParseTitle(output string) string {
	lines := strings.Split(output, "\n")

	for _, line := range lines {

		if strings.Contains(line, "[info]") && strings.Contains(line, "Downloading") {

			if m := titleRe.FindStringSubmatch(line); len(m) > 1 {

				return strings.TrimSpace(m[1])

			}

		}

	}

	return "Unknown"
}

func ParseError(output string) string {

	lines := strings.Split(output, "\n")

	for _, line := range lines {

		if m := errorRe.FindStringSubmatch(line); len(m) > 1 {

			return strings.TrimSpace(m[1])

		}

	}

	return output
}
