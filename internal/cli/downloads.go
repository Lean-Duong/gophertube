package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

var mediaExts = map[string]bool{
	".mp4": true, ".mkv": true, ".webm": true, ".avi": true,
	".m4a": true, ".mp3": true, ".opus": true,
}

// downloadedFiles lists playable files in dir.
func downloadedFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("cannot read downloads folder: %w", err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && mediaExts[strings.ToLower(filepath.Ext(e.Name()))] {
			files = append(files, e.Name())
		}
	}
	return files, nil
}

func (a *app) downloadsScreen() error {
	dir := expandPath(a.downloadsPath())
	for {
		files, err := downloadedFiles(dir)
		if err != nil {
			return err
		}
		if len(files) == 0 {
			return dialog("Downloads", S.Muted, "No downloaded videos found.")
		}
		res, err := runFzf(fzfOpts{
			Input: strings.Join(files, "\n"),
			Env:   []string{"GOPHERTUBE_DIR=" + dir},
			Args: []string{
				"--layout=reverse", "--no-info", "--prompt=> ",
				"--preview=" + downloadsPreviewCmd(),
				"--preview-window=left,50%,wrap,border-right",
				"--bind=resize:clear-screen+refresh-preview",
			},
		})
		if err != nil {
			return err
		}
		if len(res.Items) == 0 {
			continue
		}
		if err := a.playFile(filepath.Join(dir, res.Items[0])); errors.Is(err, errQuit) {
			return err
		} else if err != nil {
			if err := showError(err); err != nil {
				return err
			}
		}
	}
}
