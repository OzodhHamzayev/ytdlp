package main

import (
	"fmt"
	"urfy-dl/ytdlp"
)

func main() {
	download, f, err := ytdlp.New().Download(
		"https://youtu.be/SqtBzDPMs08?si=6piBXdZHV3PGAYS6",
		"~/Projects/learnings",
		func(pct float64) {
			fmt.Println(pct)
		},
	)

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(download, f)
}
