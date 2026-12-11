package media

// TODO(Task 2): Diese Videohub-Altlast ersetzt Task 2 durch die Bild-Info
// (exif.go); danach diese Datei löschen. Sie hält nur db/scan/preview/api
// übersetzbar, bis Task 3–6 sie neu aufbauen.

// HDRKind ist die HDR-Art eines Videos (Altlast).
type HDRKind string

const (
	HDRNone HDRKind = ""
	HDR10   HDRKind = "hdr10"
	HLG     HDRKind = "hlg"
)

// VideoInfo ist die Videohub-Videoinfo (Altlast, siehe oben).
type VideoInfo struct {
	Duration                          float64
	VideoDuration                     float64
	Width, Height                     int
	VideoCodec, AudioCodec, Container string
	Bitrate                           int64
	PixFmt, ColorTransfer             string
	ColorPrimaries                    string
	HDR                               HDRKind
	Interlaced                        bool
}
