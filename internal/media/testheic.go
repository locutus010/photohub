package media

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"testing"
)

// makeTestHEIC kodiert pngPath mit ffmpeg (libx265) zu einem HEVC-Bild und
// verpackt es als HEIC (ISO 23008-12). Grund: heif-enc braucht das libheif-
// x265-Plugin, das nicht überall installiert ist; ffmpeg erzeugt kein HEIC.
// rotation (0/90/180/270, gegen den Uhrzeigersinn) wird als irot-Box gesetzt.
func makeTestHEIC(t testing.TB, pngPath, outPath string, w, h, rotation int) {
	t.Helper()
	if w%2 != 0 || h%2 != 0 {
		t.Fatalf("Testbild: HEIC braucht gerade Maße, nicht %dx%d", w, h)
	}
	raw := outPath + ".hevc"
	if out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-i", pngPath, "-frames:v", "1",
		"-pix_fmt", "yuv420p", "-c:v", "libx265", "-x265-params", "log-level=none:keyint=1",
		"-f", "hevc", raw).CombinedOutput(); err != nil {
		t.Fatalf("Testbild: ffmpeg: %v\n%s", err, out)
	}
	stream, err := os.ReadFile(raw)
	if err != nil {
		t.Fatalf("Testbild: %v", err)
	}
	heic, err := buildHEIC(stream, w, h, rotation)
	if err != nil {
		t.Fatalf("Testbild: HEIC bauen: %v", err)
	}
	if err := os.WriteFile(outPath, heic, 0o644); err != nil {
		t.Fatalf("Testbild: %v", err)
	}
}

// splitAnnexB zerlegt einen HEVC-Bytestrom in NAL-Einheiten (ohne Startcode).
func splitAnnexB(b []byte) [][]byte {
	var nals [][]byte
	start := -1
	for i := 0; i+2 < len(b); i++ {
		if b[i] == 0 && b[i+1] == 0 && b[i+2] == 1 {
			if start >= 0 {
				nals = append(nals, bytes.TrimRight(b[start:i], "\x00"))
			}
			start = i + 3
			i += 2
		}
	}
	if start >= 0 {
		nals = append(nals, bytes.TrimRight(b[start:], "\x00"))
	}
	return nals
}

func box(typ string, payload ...[]byte) []byte {
	body := bytes.Join(payload, nil)
	out := binary.BigEndian.AppendUint32(nil, uint32(8+len(body)))
	out = append(out, typ...)
	return append(out, body...)
}

func fullBox(typ string, payload ...[]byte) []byte {
	return box(typ, append([][]byte{{0, 0, 0, 0}}, payload...)...)
}

func u16(v int) []byte { return binary.BigEndian.AppendUint16(nil, uint16(v)) }
func u32(v int) []byte { return binary.BigEndian.AppendUint32(nil, uint32(v)) }

func buildHEIC(stream []byte, w, h, rotation int) ([]byte, error) {
	var vps, sps, pps []byte
	var mdat []byte
	for _, n := range splitAnnexB(stream) {
		if len(n) < 2 {
			continue
		}
		switch typ := int(n[0]>>1) & 0x3f; {
		case typ == 32:
			vps = n
		case typ == 33:
			sps = n
		case typ == 34:
			pps = n
		case typ < 32:
			mdat = append(mdat, u32(len(n))...)
			mdat = append(mdat, n...)
		}
	}
	if vps == nil || sps == nil || pps == nil || len(mdat) == 0 {
		return nil, fmt.Errorf("VPS/SPS/PPS oder Bilddaten fehlen im HEVC-Strom")
	}
	if len(sps) < 15 {
		return nil, fmt.Errorf("SPS zu kurz")
	}
	// profile_tier_level steht ab Byte 3 der SPS (nach 2 Byte NAL-Kopf und 1 Byte Flags)
	ptl := sps[3:15] // profile/tier (1), Kompatibilität (4), Constraints (6), Level (1)

	hvcC := []byte{1}
	hvcC = append(hvcC, ptl...)
	hvcC = append(hvcC, 0xF0, 0x00, 0xFC, 0xFD, 0xF8, 0xF8, 0, 0, 0x0F, 3)
	for _, a := range []struct {
		typ int
		nal []byte
	}{{32, vps}, {33, sps}, {34, pps}} {
		hvcC = append(hvcC, 0x80|byte(a.typ))
		hvcC = append(hvcC, u16(1)...)
		hvcC = append(hvcC, u16(len(a.nal))...)
		hvcC = append(hvcC, a.nal...)
	}

	props := [][]byte{box("hvcC", hvcC), fullBox("ispe", u32(w), u32(h))}
	assoc := []byte{0x81, 0x02}
	if rotation != 0 {
		props = append(props, box("irot", []byte{byte(rotation/90) & 3}))
		assoc = append(assoc, 0x83)
	}
	ipma := fullBox("ipma", u32(1), u16(1), []byte{byte(len(assoc))}, assoc)
	iprp := box("iprp", box("ipco", props...), ipma)

	ftyp := box("ftyp", []byte("heic"), u32(0), []byte("mif1"), []byte("heic"))
	hdlr := fullBox("hdlr", u32(0), []byte("pict"), make([]byte, 12), []byte{0})
	pitm := fullBox("pitm", u16(1))
	infe := box("infe", []byte{2, 0, 0, 0}, u16(1), u16(0), []byte("hvc1"), []byte{0})
	iinf := fullBox("iinf", u16(1), infe)
	ilocFor := func(off int) []byte {
		return fullBox("iloc", []byte{0x44, 0x00}, u16(1), u16(1), u16(0), u16(1), u32(off), u32(len(mdat)))
	}
	metaLen := len(box("meta", []byte{0, 0, 0, 0}, hdlr, pitm, ilocFor(0), iinf, iprp))
	off := len(ftyp) + metaLen + 8 // 8 = mdat-Kopf
	meta := box("meta", []byte{0, 0, 0, 0}, hdlr, pitm, ilocFor(off), iinf, iprp)
	return bytes.Join([][]byte{ftyp, meta, box("mdat", mdat)}, nil), nil
}
