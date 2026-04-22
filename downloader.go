package main

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
)

type Downloader struct {
	OutputDirectory	string
}

/* Relevant Flags:
 * -x --extract-audio
 * --audio-quality (0 (best) - 10 (worst), default 5)
 * --audio-format (default=best, others=aac, alac, flac, m4a, mp3, opus, vorbis, wav)
 */
func (d *Downloader) Download(s *Song) {	
	ytdlp, err := exec.LookPath("yt-dlp")
	if err != nil {
		slog.Error("could not find yt-dlp binary in PATH")
		os.Exit(1)
	}

	args := []string{
		"--extract-audio",
		"--output", fmt.Sprintf("%v/%v - %v.%%(ext)s", d.OutputDirectory, s.Author, s.Title),
		"--", // To separate flags from URLs
		s.Source,
	}
	cmd := exec.Command(ytdlp, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		slog.Error("could not download audio", "err", err)
	}
}
