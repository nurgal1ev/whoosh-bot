package downloader

import (
	"io"
	"os/exec"
)

func DownloadVideo(url string) (io.ReadCloser, error) {
	cmd := exec.Command("yt-dlp", "-f", "best[height<=720]", "-o", "-", url)
	//cmd := exec.Command("yt-dlp", "-f", "bestvideo[height<=720]+bestaudio/best[height<=720]", "-o", "-", url)
	stdout, err := cmd.StdoutPipe()

	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	return stdout, nil
}
