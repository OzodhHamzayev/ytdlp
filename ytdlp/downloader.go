package ytdlp

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
)

type Downloader interface {
	Download(url, outputDir string, progress func(pct float64)) (title string, sizeMB float64, err error)
}

type YtDlp struct {
}
//dd
func New() *YtDlp {
	return &YtDlp{}
}

func (d YtDlp) Download(url, outputDir string, progress func(pct float64)) (title string, sizeMB float64, err error) {
	cmd := exec.Command(
		"./ytdlp/ytdlp",
		"--no-playlist",
		"--newline",
		"-f", "bestvideo[height<=480]+bestaudio/best[height<=480]", // не больше 480p
		"-o", outputDir+"/%(title)s.%(ext)s", // /path/to/file/%(title)s.%(ext)s
		url,
	)

	stdout, err := cmd.StdoutPipe()

	if err != nil {
		return "", 0, fmt.Errorf("stout pipe: %w", err)
	}

	stderr, err := cmd.StderrPipe()

	if err != nil {
		return "", 0, fmt.Errorf("stderr pipe: %w", err)
	}

	err = cmd.Start()

	if err != nil {
		return "", 0, fmt.Errorf("ytdlp not found -- install int first: %w", err)
	}

	var allLines []string
	var lastSize float64
	var totalSize float64

	scanner := bufio.NewScanner(stdout)

	for scanner.Scan() {
		line := scanner.Text()

		allLines = append(allLines, line)

		pct, ok := ParseProgress(line)

		if ok {
			progress(pct)
		}

		size, ok := ParseSize(line)

		if ok {
			lastSize = size
		}
		if strings.Contains(line, "Destination:") {
			totalSize += lastSize
			lastSize = 0 
		}
	}		
	totalSize += lastSize
	

	var errLines []string

	errScanner := bufio.NewScanner(stderr)

	for errScanner.Scan() {
		errLines = append(errLines, errScanner.Text())
	}

	err = cmd.Wait()

	if err != nil {
		errOutput := strings.Join(errLines, "\n")
		return "", 0, fmt.Errorf("%s", ParseError(errOutput))
	}

	return ParseTitle(strings.Join(allLines, "\n")), totalSize, nil
}
