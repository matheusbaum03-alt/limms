package videohandler

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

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
