package preview

import (
	"context"

	"github.com/locutus010/photohub/internal/media"
)

// Maker erzeugt die Vorschaudatei eines Bildes in outDir.
// TODO(Task 5): Schnittstelle und Generator (vipsthumbnail) neu bauen.
type Maker interface {
	Generate(ctx context.Context, src string, info media.VideoInfo, outDir string) error
}
