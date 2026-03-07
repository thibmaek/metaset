package tagger

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gcottom/audiometa/v3"
	"github.com/gcottom/flacmeta"
	"github.com/gcottom/mp3meta"
	"github.com/gcottom/mp4meta"

	"thibmaek/metaset/internal/domain"
)

var ErrUnsupportedFormat = errors.New("unsupported format for writing")

// supportedWriteExt lists extensions that audiometa can write (MP3, MP4, FLAC, OGG).
var supportedWriteExt = map[string]bool{
	".mp3": true, ".m4a": true, ".m4b": true, ".m4p": true,
	".flac": true, ".ogg": true, ".opus": true,
}

func WriteTags(path string, md domain.Metadata) error {
	ext := strings.ToLower(filepath.Ext(path))
	if !supportedWriteExt[ext] {
		return ErrUnsupportedFormat
	}

	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	tag, err := audiometa.OpenTag(f)
	if err != nil {
		return err
	}

	tag.SetArtist(md.Artist)
	tag.SetAlbumArtist(md.Artist)
	tag.SetTitle(md.Title)
	tag.SetGenre(md.Genre)
	setYear(tag, md.Year)

	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".metaset-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if err := tag.Save(tmp); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// setYear sets year/date on the tag when the concrete type supports it.
func setYear(tag audiometa.Tag, year string) {
	y := domain.NormalizeYear(year)
	if y == "" {
		return
	}
	yi, err := strconv.Atoi(y)
	if err != nil {
		return
	}
	switch t := tag.(type) {
	case *mp3meta.MP3Tag:
		t.SetYear(yi)
	case *mp4meta.MP4Tag:
		t.SetYear(yi)
	case *flacmeta.FLACTag:
		t.SetDate(y)
	}
}
