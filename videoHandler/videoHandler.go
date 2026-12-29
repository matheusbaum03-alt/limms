package videohandler

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/flac"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/wav"
	"github.com/gravity-zero/mkvgo/matroska"
	"github.com/gravity-zero/mkvgo/mp4"
)

func VideoDuration(p string) (int, error) {
	ctx := context.Background()
	switch strings.ToLower(filepath.Ext(p)) {
	case ".mkv", ".webm":
		c, err := matroska.OpenMeta(ctx, p)
		if err != nil {
			return 0, err
		}
		return int(c.DurationMs / 1000), nil
	case ".mp4":
		mc, _, err := mp4.OpenMeta(ctx, p)
		if err != nil {
			return 0, err
		}
		return int(mc.DurationMs / 1000), nil
	default:
		return 0, fmt.Errorf("bad extension")
	}
}

func ParseMusic(p string) (string, int, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", 0, err
	}
	var (
		streamer beep.StreamSeekCloser
		format   beep.Format
	)
	switch filepath.Ext(p) {
	case ".mp3":
		streamer, format, err = mp3.Decode(f)
	case ".wav":
		streamer, format, err = wav.Decode(f)
	case ".flac":
		streamer, format, err = flac.Decode(f)
	default:
		return "", 0, fmt.Errorf("invalid extension %s", filepath.Ext(p))
	}
	if err != nil {
		return "", 0, err
	}
	defer streamer.Close()
	name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
	return name, int(format.SampleRate.D(streamer.Len()).Seconds()), nil
}
