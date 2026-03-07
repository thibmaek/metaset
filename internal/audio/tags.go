package audio

import (
	"os"
	"strconv"
	"strings"

	"github.com/gcottom/audiometa/v3"
	"github.com/gcottom/flacmeta"
	"github.com/gcottom/mp3meta"
	"github.com/gcottom/mp4meta"

	"thibmaek/metaset/internal/domain"
)

// supportedReadExt lists extensions that audiometa can read (MP3, MP4, FLAC, OGG).
var supportedReadExt = map[string]bool{
	".mp3": true, ".m4a": true, ".m4b": true, ".m4p": true,
	".flac": true, ".ogg": true, ".opus": true,
}

func readExistingMetadata(path, ext string) (domain.Metadata, bool) {
	if !supportedReadExt[ext] {
		return domain.Metadata{}, false
	}

	f, err := os.Open(path)
	if err != nil {
		return domain.Metadata{}, false
	}
	defer f.Close()

	tag, err := audiometa.OpenTag(f)
	if err != nil {
		return domain.Metadata{}, false
	}

	meta := domain.Metadata{
		Artist: strings.TrimSpace(tag.GetArtist()),
		Title:  strings.TrimSpace(tag.GetTitle()),
		Genre:  strings.TrimSpace(tag.GetGenre()),
		Year:   domain.NormalizeYear(getYear(tag)),
	}
	hasAlbumArt := tag.GetCoverArt() != nil
	return meta, hasAlbumArt
}

// getYear returns the year/date from the tag when the concrete type supports it.
func getYear(tag audiometa.Tag) string {
	switch t := tag.(type) {
	case *mp3meta.MP3Tag:
		y := t.GetYear()
		if y != 0 {
			return strconv.Itoa(y)
		}
		return ""
	case *mp4meta.MP4Tag:
		y := t.GetYear()
		if y != 0 {
			return strconv.Itoa(y)
		}
		return ""
	case *flacmeta.FLACTag:
		return strings.TrimSpace(t.GetDate())
	default:
		return ""
	}
}
