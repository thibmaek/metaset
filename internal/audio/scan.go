package audio

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"thibmaek/metaset/internal/domain"
)

var supportedScanExt = map[string]bool{
	".mp3":  true,
	".m4a":  true,
	".flac": true,
	".ogg":  true,
	".opus": true,
}

// ScanProgress is reported during ScanDirWithProgress for each file being read.
type ScanProgress struct {
	Current  int    // 1-based index of file currently being read
	Total    int    // total number of matching audio files
	FileName string // name of the file currently being read
}

// ScanDirWithProgress scans dir for supported audio files and calls onProgress
// for each file before reading its metadata. It returns the same result as ScanDir.
// If onProgress is nil it is not called.
func ScanDirWithProgress(dir string, onProgress func(ScanProgress)) ([]domain.FileItem, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	// Collect matching names first so we know total and can report progress.
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if !supportedScanExt[ext] {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	total := len(names)

	var files []domain.FileItem
	for i, name := range names {
		if onProgress != nil {
			onProgress(ScanProgress{Current: i + 1, Total: total, FileName: name})
		}
		ext := strings.ToLower(filepath.Ext(name))
		fullPath := filepath.Join(dir, name)
		meta, hasAlbumArt := readExistingMetadata(fullPath, ext)
		files = append(files, domain.FileItem{
			Path:        fullPath,
			Name:        name,
			Meta:        meta,
			HasAlbumArt: hasAlbumArt,
		})
	}

	return files, nil
}

func ScanDir(dir string) ([]domain.FileItem, error) {
	return ScanDirWithProgress(dir, nil)
}
