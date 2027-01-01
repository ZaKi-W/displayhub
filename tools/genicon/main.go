// Command genicon renders the DisplayHub brand mark and writes every icon
// asset used by the app (Windows .ico, macOS .icns, tray PNGs, brand PNGs).
//
// Brand mark: two bracket arcs around a centre diamond — two machines
// circling one hub — on a violet-to-fuchsia rounded tile.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func inRoundRect(x, y, x1, y1, x2, y2, r float64) bool {
	if x < x1 || x > x2 || y < y1 || y > y2 {
		return false
	}
	cx := clamp(x, x1+r, x2-r)
	cy := clamp(y, y1+r, y2-r)
	dx, dy := x-cx, y-cy
	return dx*dx+dy*dy <= r*r
}

func inSector(x, y, cx, cy, rin, rout, a0, a1 float64) bool {
	dx, dy := x-cx, y-cy
	d := math.Hypot(dx, dy)
	if d < rin || d > rout {
		return false
	}
	a := math.Atan2(dy, dx) * 180 / math.Pi
	for a < a0 {
		a += 360
	}
	return a <= a1
}

func inDiamond(x, y, cx, cy, r float64) bool {
	return math.Abs(x-cx)+math.Abs(y-cy) <= r
}

// glyph reports whether the design-grid point (0..32) is part of the mark:
// two bracket arcs facing each other plus a solid centre diamond.
func glyph(x, y float64) bool {
	if inDiamond(x, y, 16, 16, 4.6) {
		return true
	}
	if inSector(x, y, 16, 16, 6.9, 11.3, 130, 230) {
		return true
	}
	return inSector(x, y, 16, 16, 6.9, 11.3, -50, 50)
}

type rgb struct{ r, g, b float64 }

var (
	gradA = rgb{0x6D, 0x28, 0xD9} // violet
	gradB = rgb{0xDB, 0x27, 0x77} // fuchsia
)

// renderColored draws the full brand tile: gradient rounded square + white mark.
func renderColored(size int) *image.NRGBA {
	const ss = 4
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var sr, sg, sb, sa float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					x := (float64(px) + (float64(sx)+0.5)/ss) * 32 / float64(size)
					y := (float64(py) + (float64(sy)+0.5)/ss) * 32 / float64(size)
					var r, g, b, a float64
					switch {
					case glyph(x, y):
						r, g, b, a = 255, 255, 255, 255
					case inRoundRect(x, y, 0, 0, 32, 32, 8):
						t := (x + y) / 64
						r = gradA.r + (gradB.r-gradA.r)*t
						g = gradA.g + (gradB.g-gradA.g)*t
						b = gradA.b + (gradB.b-gradA.b)*t
						a = 255
					}
					af := a / 255
					sr += r * af
					sg += g * af
					sb += b * af
					sa += af
				}
			}
			n := float64(ss * ss)
			oa := sa / n
			if oa <= 0 {
				continue
			}
			img.SetNRGBA(px, py, color.NRGBA{
				R: uint8(math.Round(sr / n / oa)),
				G: uint8(math.Round(sg / n / oa)),
				B: uint8(math.Round(sb / n / oa)),
				A: uint8(math.Round(oa * 255)),
			})
		}
	}
	return img
}

// renderTemplate draws the mark alone in black with alpha, for macOS menu bar
// template images (the system recolours them for light/dark menu bars).
func renderTemplate(size int) *image.NRGBA {
	const ss = 4
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	// Give the glyph a little breathing room so it matches native menu bar icons.
	const scale = 1.1
	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			var coverage float64
			for sy := 0; sy < ss; sy++ {
				for sx := 0; sx < ss; sx++ {
					u := (float64(px) + (float64(sx)+0.5)/ss) / float64(size)
					v := (float64(py) + (float64(sy)+0.5)/ss) / float64(size)
					x := (u - 0.5) / scale * 32
					y := (v - 0.5) / scale * 32
					x += 16
					y += 16
					if glyph(x, y) {
						coverage++
					}
				}
			}
			if coverage == 0 {
				continue
			}
			img.SetNRGBA(px, py, color.NRGBA{0, 0, 0, uint8(math.Round(coverage / (ss * ss) * 255))})
		}
	}
	return img
}

func encodePNG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err)
	}
	return buf.Bytes()
}

func maskSize(w, h int) int {
	row := ((w + 31) / 32) * 4
	return row * h
}

func dibFor(img *image.NRGBA) []byte {
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	le := binary.LittleEndian
	hdr := make([]byte, 40)
	le.PutUint32(hdr[0:], 40)
	le.PutUint32(hdr[4:], uint32(w))
	le.PutUint32(hdr[8:], uint32(h*2))
	le.PutUint16(hdr[12:], 1)
	le.PutUint16(hdr[14:], 32)
	le.PutUint32(hdr[20:], uint32(w*h*4+maskSize(w, h)))

	var buf bytes.Buffer
	buf.Write(hdr)
	for y := h - 1; y >= 0; y-- {
		for x := 0; x < w; x++ {
			c := img.NRGBAAt(x, y)
			buf.WriteByte(c.B)
			buf.WriteByte(c.G)
			buf.WriteByte(c.R)
			buf.WriteByte(c.A)
		}
	}
	buf.Write(make([]byte, maskSize(w, h)))
	return buf.Bytes()
}

type icoEntry struct {
	size int
	data []byte
}

func buildICO(entries []icoEntry) []byte {
	var buf bytes.Buffer
	le := binary.LittleEndian
	_ = binary.Write(&buf, le, uint16(0))
	_ = binary.Write(&buf, le, uint16(1))
	_ = binary.Write(&buf, le, uint16(len(entries)))
	offset := 6 + 16*len(entries)
	for _, e := range entries {
		b := byte(e.size)
		if e.size >= 256 {
			b = 0
		}
		buf.Write([]byte{b, b, 0, 0})
		_ = binary.Write(&buf, le, uint16(1))
		_ = binary.Write(&buf, le, uint16(32))
		_ = binary.Write(&buf, le, uint32(len(e.data)))
		_ = binary.Write(&buf, le, uint32(offset))
		offset += len(e.data)
	}
	for _, e := range entries {
		buf.Write(e.data)
	}
	return buf.Bytes()
}

type icnsChunk struct {
	typ  string
	size int
}

// buildICNS writes a modern PNG-based .icns accepted by macOS Finder/Dock.
func buildICNS() []byte {
	chunks := []icnsChunk{
		{"icp4", 16},
		{"icp5", 32},
		{"icp6", 64},
		{"ic07", 128},
		{"ic08", 256},
		{"ic09", 512},
		{"ic10", 1024},
	}
	var body bytes.Buffer
	le := binary.LittleEndian
	for _, c := range chunks {
		data := encodePNG(renderColored(c.size))
		body.WriteString(c.typ)
		_ = binary.Write(&body, le, uint32(8+len(data)))
		body.Write(data)
	}
	var out bytes.Buffer
	out.WriteString("icns")
	_ = binary.Write(&out, le, uint32(8+body.Len()))
	out.Write(body.Bytes())
	return out.Bytes()
}

func writeFile(path string, data []byte) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("wrote %-46s %7d bytes\n", path, len(data))
}

func main() {
	assets := filepath.Join("internal", "app", "assets")
	brand := "brand"

	// Windows .ico: DIB entries up to 64px, PNG-compressed 256px.
	var icoEntries []icoEntry
	for _, s := range []int{16, 20, 24, 32, 40, 48, 64} {
		icoEntries = append(icoEntries, icoEntry{size: s, data: dibFor(renderColored(s))})
	}
	icoEntries = append(icoEntries, icoEntry{size: 256, data: encodePNG(renderColored(256))})
	writeFile(filepath.Join(assets, "icon.ico"), buildICO(icoEntries))

	// Generic PNGs.
	writeFile(filepath.Join(assets, "icon.png"), encodePNG(renderColored(256)))
	writeFile(filepath.Join(brand, "logo-512.png"), encodePNG(renderColored(512)))
	writeFile(filepath.Join(brand, "logo-128.png"), encodePNG(renderColored(128)))

	// macOS app icon.
	writeFile(filepath.Join(assets, "icon.icns"), buildICNS())

	// macOS menu bar icons (template = black glyph with alpha).
	writeFile(filepath.Join(assets, "tray_template.png"), encodePNG(renderTemplate(64)))
	writeFile(filepath.Join(assets, "tray_regular.png"), encodePNG(renderColored(64)))
}
