package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math/rand"
	"testing"
)

// TestDenmaMCPHubID: a hub key's request and file IDs are positive database integers, else 404.
func TestDenmaMCPHubID(t *testing.T) {
	for _, s := range []string{"", "0", "-1", "x", "1.5", "2147483648", "99999999999"} {
		if _, err := denmaMCPHubID(s); err == nil {
			t.Errorf("%q: want 404", s)
		}
	}
	for s, want := range map[string]int{"1": 1, "2147483647": 2147483647} {
		if got, err := denmaMCPHubID(s); err != nil || got != want {
			t.Errorf("%q: got %d, %v", s, got, err)
		}
	}
}

// TestDenmaSupportOptimize: screenshots are stored upright, at most 1600 px, without metadata, as the smaller of JPEG and PNG.
func TestDenmaSupportOptimize(t *testing.T) {
	enc := func(img image.Image) []byte {
		var b bytes.Buffer
		png.Encode(&b, img)
		return b.Bytes()
	}
	size := func(b []byte) (int, int) {
		cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		return cfg.Width, cfg.Height
	}

	// A photo-like image: a JPEG, fitted.
	photo := image.NewNRGBA(image.Rect(0, 0, 2400, 1200))
	r := rand.New(rand.NewSource(1))
	for i := range photo.Pix {
		photo.Pix[i] = uint8(r.Intn(256))
	}
	for i := 3; i < len(photo.Pix); i += 4 {
		photo.Pix[i] = 255
	}
	u := denmaSupportOptimize(denmaSupportUpload{Name: "shot.png", ContentType: "image/png", Data: enc(photo)})
	if w, h := size(u.Data); u.ContentType != "image/jpeg" || u.Name != "shot.jpg" || w != 1600 || h != 800 || u.Thumb == nil {
		t.Errorf("photo: %s %s %dx%d, thumb %v", u.ContentType, u.Name, w, h, u.Thumb != nil)
	}

	// A flat screenshot with transparency: a PNG, opaque.
	flat := image.NewNRGBA(image.Rect(0, 0, 800, 600))
	for y := 0; y < 600; y++ {
		for x := 0; x < 800; x++ {
			if y < 60 {
				flat.Set(x, y, color.NRGBA{30, 60, 120, 255})
			}
		}
	}
	u = denmaSupportOptimize(denmaSupportUpload{Name: "ui.png", ContentType: "image/png", Data: enc(flat)})
	img, err := png.Decode(bytes.NewReader(u.Data))
	if err != nil || u.ContentType != "image/png" || u.Name != "ui.png" {
		t.Fatalf("flat: %s %s %v", u.ContentType, u.Name, err)
	}
	if _, _, _, a := img.At(400, 300).RGBA(); a != 0xffff {
		t.Errorf("flat: transparency kept (alpha %d)", a)
	}

	// A JPEG's EXIF is dropped.
	var j bytes.Buffer
	jpeg.Encode(&j, photo.SubImage(image.Rect(0, 0, 300, 200)), nil)
	exif := []byte("\xff\xe1\x00\x12Exif\x00\x00GPS-secret")
	withExif := append(append(append([]byte{}, j.Bytes()[:2]...), exif...), j.Bytes()[2:]...)
	if _, err := jpeg.Decode(bytes.NewReader(withExif)); err != nil {
		t.Fatal("jpeg with EXIF:", err)
	}
	u = denmaSupportOptimize(denmaSupportUpload{Name: "p.jpg", ContentType: "image/jpeg", Data: withExif})
	if bytes.Contains(u.Data, []byte("GPS-secret")) {
		t.Error("jpeg: EXIF kept")
	}

	// What can't be decoded is kept as sent.
	u = denmaSupportOptimize(denmaSupportUpload{Name: "x.png", ContentType: "image/png", Data: []byte("\x89PNG\r\n\x1a\nbroken")})
	if string(u.Data) != "\x89PNG\r\n\x1a\nbroken" {
		t.Error("broken: changed")
	}
}
