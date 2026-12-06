package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/v2"
	"github.com/knadh/listmonk/internal/media/providers/filesystem"
	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
)

// The crop is the biggest rectangle of the block's shape, centred on the focus and kept inside the image.
func TestDenmaMediaCropRect(t *testing.T) {
	for _, c := range []struct {
		name           string
		sw, sh, w, h   int
		fx, fy         float64
		x0, y0, x1, y1 int
	}{
		{"wide image, square block, centred", 1000, 500, 200, 200, 0.5, 0.5, 250, 0, 750, 500},
		{"wide image, focus at the left", 1000, 500, 200, 200, 0, 0.5, 0, 0, 500, 500},
		{"wide image, focus at the right", 1000, 500, 200, 200, 1, 0.5, 500, 0, 1000, 500},
		{"wide image, focus off centre", 1000, 500, 200, 200, 0.3, 0.9, 50, 0, 550, 500},
		{"tall image, square block, centred", 500, 1000, 200, 200, 0.5, 0.5, 0, 250, 500, 750},
		{"tall image, focus at the top", 500, 1000, 200, 200, 0.5, 0, 0, 0, 500, 500},
		{"tall image, focus at the bottom", 500, 1000, 200, 200, 0.5, 1, 0, 500, 500, 1000},
		{"banner from a 4:3 photo", 1600, 1200, 600, 200, 0.5, 0.2, 0, 0, 1600, 533},
		{"same shape: the whole image", 600, 400, 300, 200, 0.7, 0.7, 0, 0, 600, 400},
	} {
		r := denmaCropRect(c.sw, c.sh, c.w, c.h, c.fx, c.fy)
		if r.Min.X != c.x0 || r.Min.Y != c.y0 || r.Max.X != c.x1 || r.Max.Y != c.y1 {
			t.Errorf("%s: %v, want (%d,%d)-(%d,%d)", c.name, r, c.x0, c.y0, c.x1, c.y1)
		}
		if !r.In(image.Rect(0, 0, c.sw, c.sh)) {
			t.Errorf("%s: %v is outside the image", c.name, r)
		}
		// The shape is the block's, to within a pixel.
		if d := float64(r.Dx())*float64(c.h) - float64(r.Dy())*float64(c.w); d > float64(c.w) || -d > float64(c.w) {
			t.Errorf("%s: %v is not %d:%d", c.name, r, c.w, c.h)
		}
	}
}

// The copy is twice the block's size, and never larger than the crop it's made from.
func TestDenmaMediaCropSize(t *testing.T) {
	for _, c := range []struct {
		r            image.Rectangle
		w, h, ow, oh int
	}{
		{image.Rect(0, 0, 1600, 1200), 280, 200, 560, 400},
		{image.Rect(0, 0, 500, 500), 280, 280, 500, 500},
		{image.Rect(0, 0, 560, 400), 280, 200, 560, 400},
		{image.Rect(0, 0, 100, 71), 280, 200, 100, 71},
	} {
		if ow, oh := denmaCropSize(c.r, c.w, c.h); ow != c.ow || oh != c.oh {
			t.Errorf("%v for %dx%d: %dx%d, want %dx%d", c.r, c.w, c.h, ow, oh, c.ow, c.oh)
		}
	}
}

// A copy's name is the same for the same original, size and focus (to 0.01), and different when any changes, the original's Media ID too.
func TestDenmaMediaCropName(t *testing.T) {
	a := denmaCropName("0123456789abcdef.jpg", 7, 280, 200, denmaCropHundredths(0.504), denmaCropHundredths(0.3))
	b := denmaCropName("0123456789abcdef.jpg", 7, 280, 200, denmaCropHundredths(0.5), denmaCropHundredths(0.3))
	if a != b || !reDenmaCropName.MatchString(a) || !strings.HasPrefix(a, "0123456789abcdef-crop-") {
		t.Errorf("names %q %q", a, b)
	}
	for what, n := range map[string]string{
		"focus":    denmaCropName("0123456789abcdef.jpg", 7, 280, 200, 51, 30),
		"width":    denmaCropName("0123456789abcdef.jpg", 7, 281, 200, 50, 30),
		"height":   denmaCropName("0123456789abcdef.jpg", 7, 280, 201, 50, 30),
		"original": denmaCropName("fedcba9876543210.jpg", 7, 280, 200, 50, 30),
		"media ID": denmaCropName("0123456789abcdef.jpg", 8, 280, 200, 50, 30),
	} {
		if n == a {
			t.Errorf("a different %s gave the same name %q", what, n)
		}
	}
	// JPEG and WebP copies are JPEGs; PNG and GIF copies are PNGs.
	for src, ext := range map[string]string{"x.jpg": ".jpg", "x.jpeg": ".jpg", "x.webp": ".jpg", "x.png": ".png", "x.gif": ".png", "x.PNG": ".png"} {
		if n := denmaCropName(src, 1, 10, 10, 50, 50); !strings.HasSuffix(n, ext) || !reDenmaCropName.MatchString(n) {
			t.Errorf("%s: %q, want %s", src, n, ext)
		}
	}
}

// A block's address resolves only to a file in this center's uploads.
func TestDenmaMediaCropFile(t *testing.T) {
	a := &App{media: denmaFakeMedia{base: "https://news.example.org/c/halifax/uploads/"}}
	for in, want := range map[string]string{
		"https://news.example.org/c/halifax/uploads/abc.jpg":       "abc.jpg",
		"/c/halifax/uploads/abc.jpg":                               "abc.jpg",
		"https://news.example.org/c/halifax/uploads/a%20b.png?x=1": "a b.png",
		"https://news.example.org/c/other/uploads/abc.jpg":         "",
		"/c/other/uploads/abc.jpg":                                 "",
		"https://cdn.example.com/c/halifax/uploads/abc.jpg":        "",
		"https://news.example.org/c/halifax/uploads/sub/abc.jpg":   "",
		"https://news.example.org/uploads/abc.jpg":                 "",
		"data:image/png;base64,xx":                                 "",
		"":                                                         "",
	} {
		if got := a.denmaCropFile(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
	// A private bucket's signed addresses can't be cropped.
	if (&App{media: denmaFakeMedia{base: "https://b.s3.amazonaws.com/x/?sig=1"}}).denmaCropFile("https://b.s3.amazonaws.com/x/abc.jpg") != "" {
		t.Error("a signed address resolved")
	}
}

// A request's size and focus are checked.
func TestDenmaMediaCropParams(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	good := denmaCropInput{Width: 280, Height: 200, X: f(0.5), Y: f(0.25)}
	if w, h, x, y, err := good.params(); err != nil || w != 280 || h != 200 || x != 50 || y != 25 {
		t.Errorf("good: %d %d %d %d %v", w, h, x, y, err)
	}
	for what, in := range map[string]denmaCropInput{
		"no width":   {Height: 200, X: f(0), Y: f(0)},
		"no height":  {Width: 200, X: f(0), Y: f(0)},
		"too wide":   {Width: denmaCropMaxSide + 1, Height: 200, X: f(0), Y: f(0)},
		"no x":       {Width: 200, Height: 200, Y: f(0)},
		"no y":       {Width: 200, Height: 200, X: f(0)},
		"x over 1":   {Width: 200, Height: 200, X: f(1.01), Y: f(0)},
		"y below 0":  {Width: 200, Height: 200, X: f(0), Y: f(-0.1)},
		"negative w": {Width: -5, Height: 200, X: f(0), Y: f(0)},
	} {
		if _, _, _, _, err := in.params(); err == nil {
			t.Errorf("%s: not refused", what)
		}
	}
}

func cropTestImage(w, h int, left, right color.Color) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x < w/2 {
				img.Set(x, y, left)
			} else {
				img.Set(x, y, right)
			}
		}
	}
	return img
}

// Copies are JPEGs or PNGs, around the focus, the block's shape, twice its size or the crop's own.
func TestDenmaMediaCropImage(t *testing.T) {
	red, blue := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}
	var src bytes.Buffer
	if err := png.Encode(&src, cropTestImage(1200, 600, red, blue)); err != nil {
		t.Fatal(err)
	}
	// A square block at the left edge of a wide image: its left half, all red, scaled to 2x (200).
	out, err := denmaCropImage(src.Bytes(), 100, 100, 0, 50, false)
	if err != nil {
		t.Fatal(err)
	}
	img, format, err := image.Decode(bytes.NewReader(out))
	if err != nil || format != "png" || img.Bounds().Dx() != 200 || img.Bounds().Dy() != 200 {
		t.Fatalf("png copy: %v %v %v", format, err, img.Bounds())
	}
	if r, _, b, _ := img.At(100, 100).RGBA(); r>>8 < 250 || b>>8 > 5 {
		t.Errorf("the focus at the left gave r=%d b=%d at the middle", r>>8, b>>8)
	}
	// A block bigger than the image allows is made at the crop's own size (not enlarged), as a JPEG.
	out, err = denmaCropImage(src.Bytes(), 1000, 500, 100, 50, true)
	if err != nil {
		t.Fatal(err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil || format != "jpeg" || cfg.Width != 1200 || cfg.Height != 600 {
		t.Errorf("jpeg copy: %v %v %v x %v", format, err, cfg.Width, cfg.Height)
	}
	// A JPEG original gives a JPEG; a tall block from it keeps its shape.
	var jsrc bytes.Buffer
	if err := jpeg.Encode(&jsrc, cropTestImage(800, 600, red, blue), nil); err != nil {
		t.Fatal(err)
	}
	out, err = denmaCropImage(jsrc.Bytes(), 100, 200, 50, 50, true)
	if err != nil {
		t.Fatal(err)
	}
	cfg, _, _ = image.DecodeConfig(bytes.NewReader(out))
	if cfg.Width != 200 || cfg.Height != 400 {
		t.Errorf("tall copy: %d x %d, want 200 x 400", cfg.Width, cfg.Height)
	}
	// Something that isn't an image is refused with a message.
	if _, err := denmaCropImage([]byte("not an image"), 10, 10, 0, 0, true); err == nil {
		t.Error("a non-image wasn't refused")
	} else if _, ok := err.(denmaCropErr); !ok {
		t.Errorf("refused with %T, want a message for the panel", err)
	}
	// An image over the pixel limit is refused from its header.
	big := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR\x00\x00\x27\x10\x00\x00\x27\x10\x08\x02\x00\x00\x00")
	if _, err := denmaCropImage(big, 10, 10, 0, 0, false); err == nil {
		t.Error("an image of 100 megapixels wasn't refused")
	}
}

// What a saved e-mail shows is found: campaigns' bodies, templates (the design too) and earlier saves; and what a sent campaign shows.
func TestDenmaMediaCropUsed(t *testing.T) {
	tx := versionsTx(t)
	if _, err := tx.Exec(denmaCropsSQL); err != nil {
		t.Fatal(err)
	}
	names := []string{"a-crop-00000001.jpg", "b-crop-00000002.png", "c-crop-00000003.jpg", "d-crop-00000004.jpg", "e-crop-00000005.jpg", "f-crop-00000006.jpg"}
	var tpl int
	if err := tx.Get(&tpl, `INSERT INTO templates (name, type, subject, body, body_source) VALUES ('crop-test', 'campaign', '',
		'<p>none</p>', '{"url":"https://x.org/c/h/uploads/`+names[1]+`"}') RETURNING id`); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`INSERT INTO campaigns (uuid, name, subject, from_email, body, content_type, template_id, messenger)
		VALUES (gen_random_uuid(), 'crop-test', 's', 'a@example.org', '<img src="https://x.org/c/h/uploads/`+names[0]+`">', 'richtext', $1, 'email')`, tpl); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`INSERT INTO campaigns (uuid, name, subject, from_email, body, content_type, template_id, messenger, sent)
		VALUES (gen_random_uuid(), 'crop-test-sent', 's', 'a@example.org', '<img src="/c/h/uploads/`+names[3]+`">', 'richtext', $1, 'email', 5)`, tpl); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(`INSERT INTO denma_versions (template_id, version, data) VALUES ($1, 99, $2::jsonb)`, tpl,
		`{"body": "<img src=\"/c/h/uploads/`+names[2]+`\">", "body_source": ""}`); err != nil {
		t.Fatal(err)
	}
	var uses []denmaCropUse
	if err := tx.Select(&uses, denmaCropsUsedSQL, pq.Array(names)); err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprint(uses)
	if want := fmt.Sprint([]denmaCropUse{{names[0], false}, {names[1], false}, {names[2], false}, {names[3], true}}); got != want {
		t.Errorf("used: %s, want %s", got, want)
	}
}

// cropTestApp is a center's app on the test database (go.sh), with a folder of uploads of its own.
func cropTestApp(t *testing.T, center string) (*App, string) {
	t.Helper()
	host, name := os.Getenv("LISTMONK_db__host"), os.Getenv("LISTMONK_db__database")
	if host == "" || name == "" {
		if os.Getenv("CI") != "" {
			t.Fatal("no test database in CI")
		}
		t.Skip("no test database")
	}
	db, err := sqlx.Connect("postgres", fmt.Sprintf("host=%s port=%s user=listmonk password=listmonk dbname=%s sslmode=disable",
		host, os.Getenv("LISTMONK_db__port"), name))
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1) // the temporary table is the connection's
	for _, q := range []string{`CREATE TEMP TABLE denma_versions (id SERIAL, template_id INT, campaign_id INT, data JSONB NOT NULL)`, denmaCropsSQL} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		db.MustExec(`DROP TABLE denma_media_crops; DELETE FROM media WHERE filename LIKE 'croptest%'; DELETE FROM campaigns WHERE name = 'crop-test'; DELETE FROM templates WHERE name = 'crop-test'`)
		db.Close()
	})
	dir := t.TempDir()
	store, err := filesystem.New(filesystem.Opts{UploadPath: dir, UploadURI: "/c/test/uploads", RootURL: "http://x.example"})
	if err != nil {
		t.Fatal(err)
	}
	ko := koanf.New(".")
	if err := ko.Load(confmap.Provider(map[string]any{
		"denma.center": center, "upload.provider": "filesystem", "upload.filesystem.upload_path": dir,
	}, "."), nil); err != nil {
		t.Fatal(err)
	}
	a := &App{db: db, ko: ko, media: store, cfg: &Config{}, log: log.New(io.Discard, "", 0)}
	a.cfg.MediaUpload.Provider = "filesystem"
	old := denmaHub
	denmaHub = &denmaCenters{}
	t.Cleanup(func() { denmaHub = old })
	return a, dir
}

// cropCall posts a crop request: its status, and its answer's address or its message.
func cropCall(a *App, body string) (int, string) {
	c := echo.New().NewContext(httptest.NewRequest(http.MethodPost, "/api/denma/media/crop", strings.NewReader(body)), httptest.NewRecorder())
	err := a.DenmaCropMedia(c)
	var he *echo.HTTPError
	if errors.As(err, &he) {
		return he.Code, fmt.Sprint(he.Message)
	}
	if err != nil {
		return 0, err.Error()
	}
	var out struct{ Data struct{ URL string } }
	_ = json.Unmarshal(c.Response().Writer.(*httptest.ResponseRecorder).Body.Bytes(), &out)
	return c.Response().Status, out.Data.URL
}

// The crop request end to end: refusals, a copy made once, a copy replaced only while nothing uses it, and the sweep.
func TestDenmaMediaCropHandler(t *testing.T) {
	a, dir := cropTestApp(t, "test")
	red, blue := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}
	var src bytes.Buffer
	if err := jpeg.Encode(&src, cropTestImage(800, 600, red, blue), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := a.media.Put("croptest0001.jpg", "image/jpeg", bytes.NewReader(src.Bytes())); err != nil {
		t.Fatal(err)
	}
	for _, f := range []struct{ name, ct string }{{"croptest0001.jpg", "image/jpeg"}, {"croptest0002.pdf", "application/pdf"}} {
		a.db.MustExec(`INSERT INTO media (uuid, filename, thumb, provider, content_type, meta) VALUES (gen_random_uuid(), $1, '', 'filesystem', $2, '{}')`, f.name, f.ct)
	}
	if err := os.WriteFile(filepath.Join(dir, "croptest0003.jpg"), src.Bytes(), 0o644); err != nil { // in uploads, not in Media
		t.Fatal(err)
	}
	const base = "http://x.example/c/test/uploads/"
	req := func(file string, x float64, replaces string) string {
		return fmt.Sprintf(`{"url":%q,"width":100,"height":200,"x":%v,"y":0.5,"replaces":%q}`, file, x, replaces)
	}

	hub := &App{ko: koanf.New("."), media: a.media}
	if code, msg := cropCall(hub, req(base+"croptest0001.jpg", 0.5, "")); code != 400 || !strings.Contains(msg, "center") {
		t.Errorf("in the hub: %d %q", code, msg)
	}
	for what, u := range map[string]string{
		"another site":   "https://cdn.example.com/c/test/uploads/croptest0001.jpg",
		"another center": "http://x.example/c/other/uploads/croptest0001.jpg",
		"not in Media":   base + "croptest0003.jpg",
		"not an image":   base + "croptest0002.pdf",
		"not there":      base + "croptest9999.jpg",
		"a copy":         base + "croptest0001-crop-0123abcd.jpg",
		"no address":     "",
	} {
		if code, msg := cropCall(a, req(u, 0.5, "")); code != 400 || msg != "Only images in Media can be cropped." {
			t.Errorf("%s: %d %q", what, code, msg)
		}
	}
	for what, body := range map[string]string{
		"not JSON":     "x",
		"no focus":     `{"url":"` + base + `croptest0001.jpg","width":100,"height":200}`,
		"focus over 1": req(base+"croptest0001.jpg", 1.5, ""),
	} {
		if code, _ := cropCall(a, body); code != 400 {
			t.Errorf("%s: %d", what, code)
		}
	}

	code, left := cropCall(a, req(base+"croptest0001.jpg", 0, ""))
	if code != 200 || !strings.HasPrefix(left, base+"croptest0001-crop-") || !strings.HasSuffix(left, ".jpg") {
		t.Fatalf("a copy: %d %q", code, left)
	}
	leftFile := strings.TrimPrefix(left, base)
	b, err := os.ReadFile(filepath.Join(dir, leftFile))
	if err != nil {
		t.Fatal(err)
	}
	if cfg, format, _ := image.DecodeConfig(bytes.NewReader(b)); format != "jpeg" || cfg.Width != 200 || cfg.Height != 400 {
		t.Errorf("the copy is a %s of %d x %d, want a JPEG of 200 x 400", format, cfg.Width, cfg.Height)
	}
	before, _ := os.Stat(filepath.Join(dir, leftFile))
	time.Sleep(20 * time.Millisecond)
	if code, again := cropCall(a, req(base+"croptest0001.jpg", 0.004, "")); code != 200 || again != left {
		t.Errorf("asking again: %d %q, want %q", code, again, left)
	}
	if after, _ := os.Stat(filepath.Join(dir, leftFile)); !after.ModTime().Equal(before.ModTime()) {
		t.Error("the copy was made again")
	}
	if missing := a.denmaNotInMedia([]string{leftFile, "croptest0001.jpg", "croptest9999.jpg"}); strings.Join(missing, ",") != "croptest9999.jpg" {
		t.Errorf("an e-mail's images missing from Media: %q, want only the one that's nowhere", missing)
	}
	var media int
	a.db.Get(&media, `SELECT COUNT(*) FROM media WHERE filename LIKE '%-crop-%'`)
	if media != 0 {
		t.Errorf("%d copies in Media", media)
	}

	// A Media file named as a copy would be is never overwritten.
	clash := denmaCropName("croptest0001.jpg", mediaID(a, "croptest0001.jpg"), 100, 200, 30, 50)
	a.db.MustExec(`INSERT INTO media (uuid, filename, thumb, provider, content_type, meta) VALUES (gen_random_uuid(), $1, '', 'filesystem', 'image/jpeg', '{}')`, clash)
	if code, msg := cropCall(a, req(base+"croptest0001.jpg", 0.3, "")); code != 400 || !strings.Contains(msg, "named") {
		t.Errorf("a copy named as a Media file: %d %q", code, msg)
	}
	a.db.MustExec(`DELETE FROM media WHERE filename = $1`, clash)

	// A new focus makes a new copy; the old one is marked replaced, and stays until the sweep.
	code, right := cropCall(a, req(base+"croptest0001.jpg", 1, left))
	if code != 200 || right == left {
		t.Fatalf("a second copy: %d %q", code, right)
	}
	rightFile := strings.TrimPrefix(right, base)
	for _, f := range []string{leftFile, rightFile} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("%s: %v", f, err)
		}
	}
	var replaced int
	a.db.Get(&replaced, `SELECT COUNT(*) FROM denma_media_crops WHERE name = $1 AND touched_at < NOW() - INTERVAL '22 hours'`, leftFile)
	if replaced != 1 {
		t.Error("the replaced copy wasn't marked")
	}
	// Something that isn't a copy of this center's is left as it was.
	if code, _ := cropCall(a, req(base+"croptest0001.jpg", 0.4, base+"croptest0003.jpg")); code != 200 {
		t.Errorf("replacing a file that isn't a copy: %d", code)
	}

	// A copy a saved template shows, and one asked for again, are kept by the sweep; the rest go.
	a.db.MustExec(`INSERT INTO templates (name, type, subject, body) VALUES ('crop-test', 'campaign', '', $1)`, `<img src="`+right+`">`)
	code, mid := cropCall(a, req(base+"croptest0001.jpg", 0.5, ""))
	if code != 200 {
		t.Fatalf("a third copy: %d %q", code, mid)
	}
	midFile := strings.TrimPrefix(mid, base)
	if n := a.denmaSweepCrops(); n != 0 {
		t.Errorf("the sweep removed %d recent copies", n)
	}
	a.db.MustExec(`UPDATE denma_media_crops SET touched_at = NOW() - INTERVAL '25 hours'`)
	if code, again := cropCall(a, req(base+"croptest0001.jpg", 0.5, "")); code != 200 || again != mid {
		t.Errorf("asking again: %d %q", code, again)
	}
	if n := a.denmaSweepCrops(); n != 2 {
		t.Errorf("the sweep removed %d copies, want 2", n)
	}
	for f, want := range map[string]bool{rightFile: true, midFile: true, leftFile: false, "croptest0003.jpg": true} {
		if _, err := os.Stat(filepath.Join(dir, f)); (err == nil) != want {
			t.Errorf("after the sweep, %s there: %v, want %v", f, err == nil, want)
		}
	}
	var rows int
	a.db.Get(&rows, `SELECT COUNT(*) FROM denma_media_crops WHERE touched_at < NOW() - INTERVAL '1 hour'`)
	if rows != 0 {
		t.Errorf("after the sweep, %d copies unchecked", rows)
	}

	// A copy a sent campaign shows is kept, even once the campaign is gone.
	var tplID int
	a.db.Get(&tplID, `SELECT id FROM templates WHERE name = 'crop-test'`)
	a.db.MustExec(`INSERT INTO campaigns (uuid, name, subject, from_email, body, content_type, template_id, messenger, sent)
		VALUES (gen_random_uuid(), 'crop-test', 's', 'a@example.org', $1, 'richtext', $2, 'email', 3)`, `<img src="`+mid+`">`, tplID)
	a.db.MustExec(`UPDATE denma_media_crops SET touched_at = NOW() - INTERVAL '25 hours' WHERE name = $1`, midFile)
	a.denmaSweepCrops()
	a.db.MustExec(`DELETE FROM campaigns WHERE name = 'crop-test'`)
	a.db.MustExec(`UPDATE denma_media_crops SET touched_at = NOW() - INTERVAL '25 hours' WHERE name = $1`, midFile)
	if n := a.denmaSweepCrops(); n != 0 {
		t.Errorf("the sweep removed %d copies a sent campaign showed", n)
	}
	if _, err := os.Stat(filepath.Join(dir, midFile)); err != nil {
		t.Errorf("a sent campaign's copy was removed: %v", err)
	}

	// A copy whose file went is made again.
	os.Remove(filepath.Join(dir, midFile))
	if code, again := cropCall(a, req(base+"croptest0001.jpg", 0.5, "")); code != 200 || again != mid {
		t.Errorf("asking again: %d %q", code, again)
	}
	if _, err := os.Stat(filepath.Join(dir, midFile)); err != nil {
		t.Errorf("the copy wasn't made again: %v", err)
	}
}

// mediaID is a Media file's ID.
func mediaID(a *App, name string) int {
	var id int
	a.db.Get(&id, `SELECT id FROM media WHERE filename = $1`, name)
	return id
}
