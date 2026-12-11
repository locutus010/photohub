package preview

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Maker erzeugt die Vorschaudatei eines Bildes: outDir/thumb.webp.
type Maker interface {
	Generate(ctx context.Context, src string, outDir string) error
}

// Generator erzeugt Vorschaubilder mit vipsthumbnail.
type Generator struct {
	VipsThumbnail string // Programm, leer = "vipsthumbnail"
	Nice          int    // > 0: Aufruf über "nice -n"
}

// thumbSize ist die lange Kante des Vorschaubilds in Pixeln.
const thumbSize = 480

// Generate schreibt outDir/thumb.webp (WebP, lange Kante höchstens 480 px, Ausrichtung
// angewandt, unbeschnitten). Die Datei entsteht atomar; src wird nur gelesen.
func (g Generator) Generate(ctx context.Context, src string, outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("Vorschau-Ordner anlegen: %w", err)
	}
	tmp, err := os.CreateTemp(outDir, ".thumb-*.webp")
	if err != nil {
		return fmt.Errorf("Zwischendatei anlegen: %w", err)
	}
	tmpPath := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpPath) // nach erfolgreichem Rename wirkungslos

	prog := g.VipsThumbnail
	if prog == "" {
		prog = "vipsthumbnail"
	}
	// ">" verkleinert nur: kleine Bilder werden nicht hochskaliert.
	args := []string{src, "--size", fmt.Sprintf("%dx%d>", thumbSize, thumbSize), "-o", tmpPath + "[Q=80,strip]"}
	if g.Nice > 0 {
		args = append([]string{"-n", fmt.Sprint(g.Nice), prog}, args...)
		prog = "nice"
	}
	if out, err := exec.CommandContext(ctx, prog, args...).CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("vipsthumbnail fehlgeschlagen: %w: %s", err, strings.TrimSpace(string(out)))
	}
	if err := os.Rename(tmpPath, filepath.Join(outDir, "thumb.webp")); err != nil {
		return fmt.Errorf("Vorschau speichern: %w", err)
	}
	return nil
}
