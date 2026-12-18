//go:build ignore

// Render the Pac-Man sticker at the sizes Windows uses for an exe icon.
// Run from the repo root: go run icon/render.go
package main

import (
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

func main() {
	dir := "icon"
	for _, size := range []int{16, 32, 48, 256} {
		img := renderPac(size)
		path := filepath.Join(dir, "pacman-"+itoa(size)+".png")
		f, err := os.Create(path)
		if err != nil {
			panic(err)
		}
		if err := png.Encode(f, img); err != nil {
			f.Close()
			panic(err)
		}
		f.Close()
	}
}

func renderPac(size int) *image.NRGBA {
	const samples = 8
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	cx, cy := 0.50, 0.50
	radius := 0.46
	// A one-pixel outline still reads at 16px; larger sizes keep the sticker rim.
	outline := math.Max(1.35, float64(size)*0.05) / float64(size)
	// A wide bite disappears into the outline at 16px, so the small icon
	// keeps a shorter mouth and stays a circle.
	mouth := 0.50
	if size <= 16 {
		mouth = 0.36
		radius = 0.47
	}
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var cr, cg, cb, ca float64
			n := 0.0
			for sy := 0; sy < samples; sy++ {
				for sx := 0; sx < samples; sx++ {
					nx := (float64(x) + (float64(sx)+0.5)/samples) / float64(size)
					ny := (float64(y) + (float64(sy)+0.5)/samples) / float64(size)
					r, g, b, a := samplePac(nx, ny, cx, cy, radius, outline, mouth, size)
					cr += r
					cg += g
					cb += b
					ca += a
					n++
				}
			}
			i := img.PixOffset(x, y)
			img.Pix[i] = byte(cr / n)
			img.Pix[i+1] = byte(cg / n)
			img.Pix[i+2] = byte(cb / n)
			img.Pix[i+3] = byte(ca / n)
		}
	}
	return img
}

func samplePac(nx, ny, cx, cy, radius, outline, mouth float64, size int) (r, g, b, a float64) {
	dx := nx - cx
	dy := ny - cy
	dist := math.Hypot(dx, dy)
	if dist > radius {
		return 0, 0, 0, 0
	}
	ang := math.Atan2(dy, dx)
	if ang < 0 {
		ang = -ang
	}
	if ang < mouth {
		return 0, 0, 0, 0
	}
	if dist > radius-outline {
		return 58, 38, 22, 255
	}
	t := (ny - (cy - radius)) / (2 * radius)
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	// Cream at the top, gold at the bottom. Same stops as the on-screen body.
	br := lerp(255, 224, t)
	bg := lerp(248, 112, t)
	bb := lerp(220, 0, t)

	r = br
	g = bg
	b = bb
	a = 255

	// Eye sits up and slightly back from the mouth.
	ex := cx - radius*0.06
	ey := cy - radius*0.30
	er := radius * 0.23
	if size < 24 {
		er = radius * 0.28
		ey = cy - radius*0.22
	}
	edx := nx - ex
	edy := ny - ey
	if edx*edx/(er*er)+edy*edy/(er*er) <= 1 {
		// Dark ring, then the white of the eye.
		ring := er * 0.86
		if edx*edx/(ring*ring)+edy*edy/(ring*ring) > 1 {
			return 58, 38, 22, 255
		}
		r, g, b = 255, 255, 255
		px := ex + math.Cos(0)*er*0.16
		py := ey + math.Sin(0)*er*0.08
		pr := er * 0.46
		pdx := nx - px
		pdy := ny - py
		if pdx*pdx+pdy*pdy <= pr*pr {
			r, g, b = 20, 16, 12
			if size >= 32 {
				hx := px - pr*0.35
				hy := py - pr*0.45
				hr := pr * 0.38
				if (nx-hx)*(nx-hx)+(ny-hy)*(ny-hy) <= hr*hr {
					r, g, b = 255, 255, 255
				}
			}
		}
		return r, g, b, 255
	}

	if size >= 32 {
		// Soft cheek, low on the face and clear of the bite.
		bx := cx - radius*0.02
		by := cy + radius*0.40
		brx := radius * 0.16
		bry := radius * 0.10
		bdx := (nx - bx) / brx
		bdy := (ny - by) / bry
		if bdx*bdx+bdy*bdy <= 1 {
			return 255, 151, 168, 255
		}
		// Specular on the upper left.
		sx := cx - radius*0.32
		sy := cy - radius*0.38
		srx := radius * 0.16
		sry := radius * 0.09
		sdx := (nx - sx) / srx
		sdy := (ny - sy) / sry
		if sdx*sdx+sdy*sdy <= 1 {
			return 255, 250, 230, 255
		}
	}
	return r, g, b, a
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
