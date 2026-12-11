package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"github.com/locutus010/photohub/internal/api"
	"github.com/locutus010/photohub/internal/auth"
	"github.com/locutus010/photohub/internal/config"
	"github.com/locutus010/photohub/internal/db"
	"github.com/locutus010/photohub/internal/preview"
	"github.com/locutus010/photohub/internal/scan"
)

func main() {
	cfg, err := config.Load(os.Getenv, func(p string) bool {
		_, err := os.Stat(p)
		return err == nil
	})
	if err != nil {
		log.Fatalf("Konfiguration ungültig: %v", err)
	}
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		os.Exit(healthcheck(cfg.Port))
	}
	if err := run(cfg); err != nil {
		log.Fatalf("Fehler: %v", err)
	}
}

func healthcheck(port int) int {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + strconv.Itoa(port) + "/api/health")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Healthcheck fehlgeschlagen:", err)
		return 1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "Healthcheck fehlgeschlagen: Status", resp.StatusCode)
		return 1
	}
	return 0
}

// checkTools prüft, ob die externen Programme (vips, vipsthumbnail, exiftool) aufrufbar sind.
// Ohne sie bliebe die Bibliothek leer oder ohne Vorschau, ohne dass jemand merkt, warum.
func checkTools(cfg config.Config, lookPath func(string) (string, error)) error {
	for _, name := range []string{cfg.Vips, cfg.VipsThumbnail, cfg.ExifTool} {
		if _, err := lookPath(name); err != nil {
			return fmt.Errorf("Programm %q nicht gefunden (%v) – bitte installieren (libvips-tools, exiftool) "+
				"oder den Pfad über PH_VIPS, PH_VIPSTHUMBNAIL bzw. PH_EXIFTOOL setzen", name, err)
		}
	}
	return nil
}

func run(cfg config.Config) error {
	if err := checkTools(cfg, exec.LookPath); err != nil {
		return err
	}
	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return fmt.Errorf("Datenordner %s anlegen: %w – %s", cfg.DataDir, err, chownHint(cfg.DataDir))
	}
	if err := checkWritable(cfg.DataDir); err != nil {
		return err
	}
	database, err := db.Open(filepath.Join(cfg.DataDir, "photohub.db"))
	if err != nil {
		return err
	}
	defer database.Close()
	authSvc := &auth.Service{DB: database}
	if err := authSvc.EnsurePassword(cfg.Password); err != nil {
		return fmt.Errorf("Passwort speichern: %w", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	scanner := &scan.Scanner{DB: database, MediaRoot: cfg.MediaRoot, ExifTool: cfg.ExifTool}
	queue := &preview.Queue{
		DB:        database,
		Gen:       preview.Generator{VipsThumbnail: cfg.VipsThumbnail, Nice: 10},
		MediaRoot: cfg.MediaRoot,
		CacheDir:  cfg.DataDir,
		Workers:   cfg.PreviewWorkers,
	}
	scanner.OnDone = queue.Wake
	heic := &preview.HEICCache{Vips: cfg.Vips, Dir: filepath.Join(cfg.DataDir, "heic"), MaxBytes: cfg.HEICCacheBytes}
	forgetHEIC := func(id int64) {
		if err := heic.Forget(id); err != nil {
			log.Printf("HEIC-Ansichtsbild %d löschen fehlgeschlagen: %v", id, err)
		}
	}
	scanner.OnRemoved = forgetHEIC
	// Geänderte Quelle: das zwischengespeicherte JPEG ist veraltet, auch wenn die neue Datei
	// eine ältere Änderungszeit trägt (der Cache vergleicht nur Zeitstempel).
	scanner.OnChanged = forgetHEIC
	go queue.Run(ctx)
	scanTrigger := make(chan struct{}, 1)
	go scan.Loop(ctx, scanner, cfg.ScanInterval, scanTrigger)

	srv := &http.Server{
		Addr: ":" + strconv.Itoa(cfg.Port),
		Handler: api.NewRouter(api.Deps{
			Auth: authSvc, DB: database, Scanner: scanner, ScanTrigger: scanTrigger, CacheDir: cfg.DataDir,
			MediaRoot: cfg.MediaRoot, HEIC: heic,
			PreviewStats: func() api.PreviewStats {
				p, d, f, err := database.PreviewCounts()
				if err != nil {
					log.Printf("Vorschau-Zähler lesen fehlgeschlagen: %v", err)
				}
				return api.PreviewStats{Pending: p, Done: d, Failed: f}
			},
		}),
		ReadHeaderTimeout: 10 * time.Second,
		// Anfragen hängen am Programm-Kontext: Beim Beenden brechen laufende Anfragen
		// (z. B. eine HEIC-Umwandlung) sofort ab, statt bis zum Timeout zu blockieren.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Printf("Photohub läuft auf Port %d", cfg.Port)

	select {
	case err := <-errc:
		stop()
		return err
	case <-ctx.Done():
	}
	log.Println("Beende Photohub …")
	err = stopServer(srv, stop, 3*time.Second)
	return err
}

// checkWritable prüft vor dem Öffnen der Datenbank, ob der Datenordner beschreibbar
// ist. Sonst meldet SQLite nur „unable to open database file“, ohne Hinweis, was zu tun ist.
func checkWritable(dir string) error {
	f, err := os.CreateTemp(dir, ".schreibtest-*")
	if err != nil {
		return fmt.Errorf("Datenordner %s ist nicht beschreibbar (%v) – %s", dir, err, chownHint(dir))
	}
	name := f.Name()
	f.Close()
	return os.Remove(name)
}

func chownHint(dir string) string {
	return fmt.Sprintf("Photohub läuft als UID %d; der Ordner muss ihr gehören. Am Host den eingehängten "+
		"Ordner freigeben, z. B.: chown -R %d:%d <Host-Pfad zu %s>", os.Getuid(), os.Getuid(), os.Getgid(), dir)
}

// stopServer beendet den HTTP-Server: laufende Anfragen werden abgebrochen,
// fertige Antworten bekommen bis zu grace Zeit. Danach werden übrige
// Verbindungen getrennt – etwa Downloads, deren
// Browser nicht mehr liest. Das ist beim Beenden gewollt und kein Fehler.
func stopServer(srv *http.Server, cancelRequests context.CancelFunc, grace time.Duration) error {
	cancelRequests()
	shutCtx, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	err := srv.Shutdown(shutCtx)
	if errors.Is(err, context.DeadlineExceeded) {
		log.Println("Offene Verbindungen (z. B. Downloads) werden getrennt")
		err = srv.Close()
	}
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
