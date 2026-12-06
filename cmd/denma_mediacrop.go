package main

// denma: cropped copies of Media images for the visual builder's Image blocks; one copy per block, removed when nothing uses it.

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/disintegration/imaging"
	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
	_ "golang.org/x/image/webp" // WebP images can be cropped
)

const (
	denmaCropMaxSide   = 1200           // px, a block's width or height
	denmaCropMaxPixels = 50_000_000     // px, the original's width times height
	denmaCropQuality   = 85             // JPEG
	denmaCropBodyMax   = 4 << 10        // bytes of a request
	denmaCropKeep      = 24 * time.Hour // an unused copy is kept this long after it was last asked for
	denmaCropReplaced  = time.Hour      // an unused copy is kept this long after it was replaced
	denmaCropSweepMax  = 500            // copies checked in one sweep
	denmaCropPerHour   = 300            // copies a center makes, or tries to, in an hour
	denmaCropMarker    = "-crop-"       // between the original's name and the copy's hash
)

// denmaCropsSQL makes the table of a center's copies (in denmaFeaturesSQL).
const denmaCropsSQL = `
CREATE TABLE IF NOT EXISTS denma_media_crops (
    name       TEXT PRIMARY KEY,
    source     TEXT NOT NULL,
    touched_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    kept       BOOLEAN NOT NULL DEFAULT false -- a sent campaign shows it
);
CREATE INDEX IF NOT EXISTS denma_media_crops_touched ON denma_media_crops (touched_at);`

// denmaCropsUsedSQL gives those of the names ($1) that a saved campaign, template (the design too), or an earlier save of one, shows, and whether a sent campaign does.
const denmaCropsUsedSQL = `
WITH t AS MATERIALIZED (
    SELECT x, sent FROM (
        SELECT concat(body, body_source, altbody) AS x, sent > 0 AS sent FROM campaigns
        UNION ALL SELECT concat(body, body_source), false FROM templates
        UNION ALL SELECT data::TEXT, false FROM denma_versions
    ) s WHERE strpos(x, '-crop-') > 0
)
SELECT n AS name, bool_or(t.sent) AS sent FROM unnest($1::TEXT[]) n JOIN t ON strpos(t.x, n) > 0 GROUP BY n ORDER BY n`

// denmaCropUse is a copy something saved shows.
type denmaCropUse struct {
	Name string `db:"name"`
	Sent bool   `db:"sent"`
}

var (
	denmaCropByCenter = newDenmaThrottle(denmaCropPerHour, time.Hour)
	reDenmaCropName   = regexp.MustCompile(`-crop-[0-9a-f]{12}\.(jpg|png)$`)
	denmaCropSources  = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".gif": true, ".webp": true}
)

// denmaCropErr is a refusal the panel can show.
type denmaCropErr string

func (e denmaCropErr) Error() string { return string(e) }

// denmaCropRect is the largest rectangle of the shape w:h that fits in a srcW x srcH image, centred on the focus (fx, fy; 0..1 of the image) and kept inside it.
func denmaCropRect(srcW, srcH, w, h int, fx, fy float64) image.Rectangle {
	cw, ch := srcW, srcH
	if srcW*h >= srcH*w { // wider than the shape: full height
		cw = int(math.Round(float64(srcH) * float64(w) / float64(h)))
	} else {
		ch = int(math.Round(float64(srcW) * float64(h) / float64(w)))
	}
	cw, ch = min(max(cw, 1), srcW), min(max(ch, 1), srcH)
	x := min(max(int(math.Round(fx*float64(srcW)-float64(cw)/2)), 0), srcW-cw)
	y := min(max(int(math.Round(fy*float64(srcH)-float64(ch)/2)), 0), srcH-ch)
	return image.Rect(x, y, x+cw, y+ch)
}

// denmaCropSize is the copy's size: twice the block's, or the crop's own if that's smaller.
func denmaCropSize(r image.Rectangle, w, h int) (int, int) {
	if r.Dx() <= 2*w || r.Dy() <= 2*h {
		return r.Dx(), r.Dy()
	}
	return 2 * w, 2 * h
}

// denmaCropHundredths is a focus rounded to 0.01, as a whole number.
func denmaCropHundredths(f float64) int { return int(math.Round(f * 100)) }

// denmaCropName is the copy's file name: the original's, a marker, and a hash of the original (its name and Media ID), size and focus (in hundredths).
func denmaCropName(source string, id, w, h, xh, yh int) string {
	ext := strings.ToLower(path.Ext(source))
	out := ".jpg"
	if ext == ".png" || ext == ".gif" {
		out = ".png"
	}
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d|%d|%d|%d", source, id, w, h, xh, yh)))
	return strings.TrimSuffix(source, path.Ext(source)) + denmaCropMarker + hex.EncodeToString(sum[:6]) + out
}

// denmaCropImage is the copy of an image's data, as a JPEG or PNG: upright, cropped around the focus, scaled.
func denmaCropImage(data []byte, w, h, xh, yh int, asJPEG bool) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, denmaCropErr("The image can't be read, so it can't be cropped.")
	}
	if cfg.Width*cfg.Height > denmaCropMaxPixels {
		return nil, denmaCropErr(fmt.Sprintf("The image is %d x %d pixels, too large to crop.", cfg.Width, cfg.Height))
	}
	if why := denmaMediaTooLarge(data); why != "" {
		return nil, denmaCropErr("The image " + why + ".")
	}
	img, err := imaging.Decode(bytes.NewReader(data), imaging.AutoOrientation(true))
	if err != nil {
		return nil, denmaCropErr("The image can't be read, so it can't be cropped.")
	}
	b := img.Bounds()
	r := denmaCropRect(b.Dx(), b.Dy(), w, h, float64(xh)/100, float64(yh)/100)
	out := imaging.Crop(img, r.Add(b.Min))
	if ow, oh := denmaCropSize(r, w, h); ow != r.Dx() || oh != r.Dy() {
		out = imaging.Resize(out, ow, oh, imaging.Lanczos)
	}
	var buf bytes.Buffer
	if asJPEG {
		flat := imaging.Overlay(imaging.New(out.Bounds().Dx(), out.Bounds().Dy(), color.White), out, image.Pt(0, 0), 1)
		err = jpeg.Encode(&buf, flat, &jpeg.Options{Quality: denmaCropQuality})
	} else {
		err = (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&buf, out)
	}
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// denmaCropFile is the name of the file in the center's uploads that an image address in a block shows, or "".
func (a *App) denmaCropFile(addr string) string {
	if a.media == nil {
		return ""
	}
	base := a.media.GetURL("")
	u, err := url.Parse(base)
	if err != nil || u.RawQuery != "" {
		return ""
	}
	return denmaUploadName(u, base, addr)
}

// denmaCropInput is a crop request.
type denmaCropInput struct {
	URL      string   `json:"url"`
	Width    float64  `json:"width"`
	Height   float64  `json:"height"`
	X        *float64 `json:"x"`
	Y        *float64 `json:"y"`
	Replaces string   `json:"replaces"`
}

// params is the request's block size and focus (in hundredths), or why it's refused.
func (in denmaCropInput) params() (w, h, xh, yh int, err error) {
	w, h = int(math.Round(in.Width)), int(math.Round(in.Height))
	if w < 1 || h < 1 || w > denmaCropMaxSide || h > denmaCropMaxSide {
		return 0, 0, 0, 0, denmaCropErr(fmt.Sprintf("The image's width and height must be between 1 and %d.", denmaCropMaxSide))
	}
	if in.X == nil || in.Y == nil || *in.X < 0 || *in.X > 1 || *in.Y < 0 || *in.Y > 1 || math.IsNaN(*in.X+*in.Y) {
		return 0, 0, 0, 0, denmaCropErr("The focus point must be between 0 and 1.")
	}
	return w, h, denmaCropHundredths(*in.X), denmaCropHundredths(*in.Y), nil
}

// denmaCropStored reports whether the copy's file is there; only the filesystem can tell, so other storage says yes.
func (a *App) denmaCropStored(name string) bool {
	if a.ko.String("upload.provider") != "filesystem" {
		return true
	}
	_, err := os.Stat(filepath.Join(a.ko.String("upload.filesystem.upload_path"), name))
	return err == nil
}

// DenmaCropMedia makes the cropped copy of a Media image for an Image block: {"url", "width", "height", "x", "y", "replaces"}.
func (a *App) DenmaCropMedia(c echo.Context) error {
	if !a.denmaInCenter() {
		return echo.NewHTTPError(http.StatusBadRequest, "Only a center's images can be cropped.")
	}
	var in denmaCropInput
	c.Request().Body = http.MaxBytesReader(c.Response(), c.Request().Body, denmaCropBodyMax)
	if err := json.NewDecoder(c.Request().Body).Decode(&in); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request.")
	}
	w, h, xh, yh, err := in.params()
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if strings.Contains(a.media.GetURL(""), "?") { // signed addresses expire
		return echo.NewHTTPError(http.StatusBadRequest, "Images can't be cropped with this center's file storage.")
	}

	notMedia := echo.NewHTTPError(http.StatusBadRequest, "Only images in Media can be cropped.")
	source := a.denmaCropFile(in.URL)
	if source == "" || !denmaCropSources[strings.ToLower(path.Ext(source))] {
		return notMedia
	}
	var id int
	if err := a.db.Get(&id, `SELECT id FROM media WHERE filename = $1 AND provider = $2 AND content_type LIKE 'image/%' ORDER BY id LIMIT 1`,
		source, a.cfg.MediaUpload.Provider); errors.Is(err, sql.ErrNoRows) {
		return notMedia
	} else if err != nil {
		return denmaInternal(err)
	}

	name := denmaCropName(source, id, w, h, xh, yh)
	var taken bool
	if err := a.db.Get(&taken, `SELECT EXISTS (SELECT 1 FROM media WHERE filename = $1 OR thumb = $1)`, name); err != nil {
		return denmaInternal(err)
	}
	if taken {
		return echo.NewHTTPError(http.StatusBadRequest, "The image can't be cropped: Media has a file named as its copy would be.")
	}
	var added bool
	if err := a.db.Get(&added, `INSERT INTO denma_media_crops (name, source) VALUES ($1, $2)
		ON CONFLICT (name) DO UPDATE SET touched_at = NOW() RETURNING xmax = 0`, name, source); err != nil {
		return denmaInternal(err)
	}
	if added || !a.denmaCropStored(name) {
		if err := a.denmaCropMakeOnce(c, source, name, w, h, xh, yh, added); err != nil {
			if added && (a.ko.String("upload.provider") != "filesystem" || !a.denmaCropStored(name)) {
				_, _ = a.db.Exec(`DELETE FROM denma_media_crops WHERE name = $1`, name)
			}
			var ce denmaCropErr
			if errors.As(err, &ce) {
				return echo.NewHTTPError(http.StatusBadRequest, ce.Error())
			}
			var he *echo.HTTPError
			if errors.As(err, &he) {
				return err
			}
			return denmaInternal(err)
		}
	}
	if old := a.denmaCropFile(in.Replaces); old != "" && old != name && reDenmaCropName.MatchString(old) {
		if _, err := a.db.Exec(`UPDATE denma_media_crops SET touched_at = LEAST(touched_at, NOW() - $2 * INTERVAL '1 second') WHERE name = $1`,
			old, int((denmaCropKeep - denmaCropReplaced).Seconds())); err != nil {
			a.log.Printf("denma: error marking a cropped copy as replaced: %v", err)
		}
	}
	return c.JSON(http.StatusOK, okResp{map[string]string{"url": a.media.GetURL(name)}})
}

// denmaCropMakeOnce makes the copy within the center's hourly limit, one image at a time, unless another request made it meanwhile.
func (a *App) denmaCropMakeOnce(c echo.Context, source, name string, w, h, xh, yh int, added bool) error {
	center := a.ko.String("denma.center")
	if wait := denmaCropByCenter.wait(center); wait > 0 {
		return denmaTooMany(wait)
	}
	release, err := denmaMediaTakeTurn(c)
	if err != nil {
		return err
	}
	defer release()
	if !added && a.ko.String("upload.provider") == "filesystem" && a.denmaCropStored(name) {
		return nil
	}
	denmaCropByCenter.add(center)
	return a.denmaCropMake(source, name, w, h, xh, yh)
}

// denmaCropMake crops the original into the copy and stores it.
func (a *App) denmaCropMake(source, name string, w, h, xh, yh int) error {
	if err := a.denmaCheckUploadRoom(); err != nil {
		return err
	}
	data, err := a.media.GetBlob(source)
	if err != nil {
		return denmaCropErr("The image can't be read, so it can't be cropped.")
	}
	out, err := denmaCropImage(data, w, h, xh, yh, strings.HasSuffix(name, ".jpg"))
	if err != nil {
		return err
	}
	ct := "image/png"
	if strings.HasSuffix(name, ".jpg") {
		ct = "image/jpeg"
	}
	if _, err := a.media.Put(name, ct, bytes.NewReader(out)); err != nil {
		_ = a.media.Delete(name)
		return err
	}
	return nil
}

// denmaSweepCrops removes the copies nothing saved shows that were last asked for over a day ago, or replaced over an hour ago; a sent campaign's are kept.
func (a *App) denmaSweepCrops() (removed int) {
	keep := int(denmaCropKeep.Seconds())
	var old []string
	if err := a.db.Select(&old, `SELECT name FROM denma_media_crops WHERE NOT kept AND touched_at < NOW() - $1 * INTERVAL '1 second'
		ORDER BY touched_at LIMIT $2`, keep, denmaCropSweepMax); err != nil || len(old) == 0 {
		if err != nil {
			a.log.Printf("denma: error finding cropped copies to remove: %v", err)
		}
		return 0
	}
	var uses []denmaCropUse
	if err := a.db.Select(&uses, denmaCropsUsedSQL, pq.Array(old)); err != nil {
		a.log.Printf("denma: error checking what uses cropped copies: %v", err)
		return 0
	}
	used, sent := []string{}, []string{}
	for _, u := range uses {
		used = append(used, u.Name)
		if u.Sent {
			sent = append(sent, u.Name)
		}
	}
	if len(used) > 0 {
		if _, err := a.db.Exec(`UPDATE denma_media_crops SET touched_at = NOW(), kept = kept OR name = ANY($2) WHERE name = ANY($1)`,
			pq.Array(used), pq.Array(sent)); err != nil {
			a.log.Printf("denma: error marking cropped copies as used: %v", err)
		}
	}
	for _, n := range old {
		if !slices.Contains(used, n) && a.denmaCropRemove(n, keep) {
			removed++
		}
	}
	return removed
}

// denmaCropRemove deletes a copy's record and file if it wasn't asked for since; a Media file of its name is kept.
func (a *App) denmaCropRemove(name string, keep int) bool {
	tx, err := a.db.Beginx()
	if err != nil {
		a.log.Printf("denma: error removing a cropped copy: %v", err)
		return false
	}
	defer tx.Rollback()
	var inMedia bool
	if err := tx.Get(&inMedia, `DELETE FROM denma_media_crops WHERE name = $1 AND NOT kept AND touched_at < NOW() - $2 * INTERVAL '1 second'
		RETURNING EXISTS (SELECT 1 FROM media WHERE filename = $1 OR thumb = $1)`, name, keep); err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			a.log.Printf("denma: error removing a cropped copy: %v", err)
		}
		return false
	}
	if !inMedia {
		if err := a.media.Delete(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			a.log.Printf("denma: error deleting a cropped copy: %v", err)
			return false
		}
	}
	return tx.Commit() == nil
}

// denmaStartMediaCrops adds the hourly sweep to a center's cron.
func denmaStartMediaCrops(a *App) {
	if a.crons == nil || !a.denmaInCenter() {
		return
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte("crops" + a.ko.String("denma.center")))
	minute := int(h.Sum32() % 60)
	if _, err := denmaEveryMinute(a, 50, "media-crops", func() {
		if time.Now().Minute() == minute {
			a.denmaSweepCrops()
		}
	}); err != nil {
		a.log.Printf("denma: error adding the cropped copies' job: %v", err)
	}
}
