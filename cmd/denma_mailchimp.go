package main

// denma: a Mailchimp audience export (its ZIP or one of its CSVs), imported file by file as what each holds.

import (
	"archive/zip"
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/knadh/listmonk/internal/subimporter"
	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
)

// denmaMCMaxFiles is how many CSVs of a Mailchimp ZIP are read.
const denmaMCMaxFiles = 4

// denmaMCOrder is the order a Mailchimp export's files are imported in: blocklisting first.
var denmaMCOrder = map[string]int{subimporter.DenmaMailchimpCleaned: 0, subimporter.DenmaMailchimpUnsubscribed: 1, subimporter.DenmaMailchimpSubscribed: 2}

// errDenmaMCMode is a Mailchimp export given in Blocklist mode.
const errDenmaMCMode = "This is a Mailchimp export: each of its files is imported as what it holds. Choose Subscribe, and the lists for its subscribed contacts."

// denmaMCPart is one CSV of a Mailchimp export.
type denmaMCPart struct {
	name string
	kind string
	open func() (io.ReadCloser, error)
}

// denmaMailchimpParts are the CSVs of a Mailchimp export in the upload, in import order, and those skipped; nil if it isn't one.
func denmaMailchimpParts(f io.ReaderAt, size int64, upload string) ([]denmaMCPart, []string, error) {
	var parts []denmaMCPart
	if strings.HasSuffix(strings.ToLower(upload), ".csv") {
		parts = []denmaMCPart{{name: upload, open: func() (io.ReadCloser, error) {
			return io.NopCloser(io.LimitReader(io.NewSectionReader(f, 0, size), denmaMaxBody)), nil
		}}}
	} else {
		z, err := zip.NewReader(f, size)
		if err != nil {
			return nil, nil, nil // denmaImportOpen says why
		}
		for _, zf := range z.File {
			name := zf.FileInfo().Name()
			if zf.FileInfo().IsDir() || !strings.HasSuffix(strings.ToLower(name), ".csv") {
				continue
			}
			zf := zf
			parts = append(parts, denmaMCPart{name: name, open: func() (io.ReadCloser, error) {
				r, err := zf.Open()
				if err != nil {
					return nil, fmt.Errorf("Error reading %s in the ZIP file: %v", name, err)
				}
				return denmaLimitedCloser{&denmaLimited{r, denmaMaxBody}, r}, nil
			}})
			if len(parts) > denmaMCMaxFiles {
				break
			}
		}
	}
	for i := range parts {
		r, err := parts[i].open()
		if err != nil {
			return nil, nil, err
		}
		parts[i].kind, _ = subimporter.DenmaMailchimpHeader(r, ',')
		r.Close()
		if i == 0 && parts[i].kind == "" {
			return nil, nil, nil // the importer reads the first CSV as usual
		}
	}
	if len(parts) > denmaMCMaxFiles {
		return nil, nil, fmt.Errorf("The ZIP file has more than %d CSV files: a Mailchimp export has 3.", denmaMCMaxFiles)
	}

	var (
		out     []denmaMCPart
		skipped []string
		kinds   = map[string]bool{}
	)
	for _, p := range parts {
		base := strings.ToLower(filepath.Base(p.name))
		switch {
		case p.kind == "":
			return nil, nil, fmt.Errorf("The ZIP file has a Mailchimp export and other files: import the other files on their own.")
		case strings.HasPrefix(base, "archived"),
			p.kind == subimporter.DenmaMailchimpSubscribed && !strings.HasPrefix(base, "subscribed"):
			skipped = append(skipped, p.name)
		case kinds[p.kind]:
			return nil, nil, fmt.Errorf("The ZIP file has more than one file of %s contacts.", p.kind)
		default:
			kinds[p.kind] = true
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("%s isn't imported: only Mailchimp's subscribed, unsubscribed and cleaned files are, as it names them (subscribed_….csv and so on).",
			strings.Join(skipped, ", "))
	}
	sort.SliceStable(out, func(i, j int) bool { return denmaMCOrder[out[i].kind] < denmaMCOrder[out[j].kind] })
	return out, skipped, nil
}

// denmaMCOpt is the import of a Mailchimp export's file: its subscribed contacts as the form says, the others blocklisted with why.
func denmaMCOpt(opt subimporter.SessionOpt, upload string, p denmaMCPart) subimporter.SessionOpt {
	if p.name != upload {
		opt.Filename = upload + ": " + p.name
	}
	switch p.kind {
	case subimporter.DenmaMailchimpUnsubscribed, subimporter.DenmaMailchimpCleaned:
		opt.Mode, opt.SubStatus, opt.ListIDs = subimporter.ModeBlocklist, "unsubscribed", nil
		opt.OverwriteUserInfo, opt.OverwriteSubStatus, opt.Overwrite = false, false, false
		opt.DenmaConsent, opt.DenmaAutomations = false, false
		opt.DenmaBlockReason = denmaOptOutUnsubscribed
		if p.kind == subimporter.DenmaMailchimpCleaned {
			opt.DenmaBlockReason = denmaImportBounced
		}
	}
	return opt
}

// denmaMCPreview is what each file of a Mailchimp export would do.
type denmaMCPreview struct {
	Files   []denmaMCFile `json:"files"`
	Skipped []string      `json:"skipped"` // archived contacts' files, not imported
}

type denmaMCFile struct {
	File         string             `json:"file"`
	Kind         string             `json:"kind"`
	Rows         int                `json:"rows"`
	Valid        int                `json:"valid"`
	New          int                `json:"new"`
	Existing     int                `json:"existing"`
	ProblemCount int                `json:"problem_count"`
	StopsAt      int                `json:"stops_at"`
	Error        string             `json:"error"`
	Encoding     string             `json:"encoding"`
	Blocked      denmaImportBlocked `json:"blocked"`
	BlockDates   *denmaImportDates  `json:"block_dates"`
}

// denmaMailchimpPreview previews each file of a Mailchimp export; the main preview is its subscribed file's, or its first.
func (a *App) denmaMailchimpPreview(ctx context.Context, parts []denmaMCPart, skipped []string, opt subimporter.SessionOpt, listIDs []int) (denmaImportPreview, error) {
	mc := &denmaMCPreview{Files: []denmaMCFile{}, Skipped: append([]string{}, skipped...)}
	if opt.Mode != subimporter.ModeSubscribe {
		p := denmaNewPreview()
		p.File, p.Error, p.Mailchimp = parts[0].name, errDenmaMCMode, mc
		return p, nil
	}
	const delim = ','
	var main *denmaImportPreview
	for _, part := range parts {
		r, enc, err := subimporter.DenmaUTF8Reader(part.open)
		if err != nil {
			return denmaImportPreview{}, echo.NewHTTPError(http.StatusBadRequest, denmaImportReadError(part.name, err))
		}
		rc := subimporter.DenmaMailchimpReader(r, delim)
		p, addrs, entries := denmaReadImport(ctx, rc, delim, a.denmaImportValidate(opt))
		rc.Close()
		r.Close()
		if err := ctx.Err(); err != nil {
			return denmaImportPreview{}, err
		}
		p.File, p.Encoding = part.name, enc
		popt := denmaMCOpt(opt, part.name, part)
		if p.Error == "" && len(addrs) > 0 {
			ids := listIDs
			if popt.Mode != subimporter.ModeSubscribe {
				ids = nil
			}
			if err := a.denmaPreviewCenter(&p, addrs, entries, popt, ids); err != nil {
				return denmaImportPreview{}, err
			}
		}
		mc.Files = append(mc.Files, denmaMCFile{File: part.name, Kind: part.kind, Rows: p.Rows, Valid: p.Valid, New: p.New, Existing: p.Existing,
			ProblemCount: p.ProblemCount, StopsAt: p.StopsAt, Error: p.Error, Encoding: p.Encoding, Blocked: p.Blocked, BlockDates: p.BlockDates})
		if main == nil || part.kind == subimporter.DenmaMailchimpSubscribed {
			p := p
			main = &p
		}
	}
	for _, f := range mc.Files {
		if f.Error != "" && main.Error == "" {
			main.Error = f.File + ": " + f.Error
		}
	}
	main.Mailchimp = mc
	return *main, nil
}

// denmaImportMailchimp imports a Mailchimp export file by file, as one import; false if the upload isn't one.
func (a *App) denmaImportMailchimp(c echo.Context, opt subimporter.SessionOpt, upload *denmaImportFiles) (bool, error) {
	f, err := os.Open(upload.paths[0])
	if err != nil {
		return true, echo.NewHTTPError(http.StatusInternalServerError, a.i18n.Ts("import.errorCopyingFile", "error", err.Error()))
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return true, echo.NewHTTPError(http.StatusInternalServerError, a.i18n.Ts("import.errorCopyingFile", "error", err.Error()))
	}
	parts, _, err := denmaMailchimpParts(f, info.Size(), opt.Filename)
	if parts == nil && err == nil {
		return false, nil
	}
	if err := denmaImportAllLists(c); err != nil {
		return true, err
	}
	if err != nil {
		return true, echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}
	if opt.Mode != subimporter.ModeSubscribe {
		return true, echo.NewHTTPError(http.StatusBadRequest, errDenmaMCMode)
	}
	if s := a.importer.GetStats().Status; s == subimporter.StatusImporting || s == subimporter.StatusStopping {
		return true, echo.NewHTTPError(http.StatusBadRequest, a.i18n.T("import.alreadyRunning"))
	}

	dir, err := os.MkdirTemp("", "listmonk")
	if err != nil {
		return true, echo.NewHTTPError(http.StatusInternalServerError, a.i18n.Ts("import.errorCopyingFile", "error", err.Error()))
	}
	upload.paths = append(upload.paths, dir)
	var (
		paths = make([]string, len(parts))
		opts  = make([]subimporter.SessionOpt, len(parts))
		total int
	)
	for i, part := range parts {
		paths[i] = filepath.Join(dir, fmt.Sprintf("%d.csv", i))
		n, err := denmaMCWrite(part, paths[i])
		if err != nil {
			return true, echo.NewHTTPError(http.StatusBadRequest, err.Error())
		}
		total += n
		opts[i] = denmaMCOpt(opt, opt.Filename, part)
	}

	// Each file is recorded as an import; none is, if the import doesn't start.
	var ids []int
	unrecord := func() {
		if _, err := a.db.Exec(`DELETE FROM denma_imports WHERE id = ANY($1)`, pq.Array(ids)); err != nil {
			a.log.Printf("denma: error removing the record of an import that didn't start: %v", err)
		}
	}
	for i := range opts {
		if err := a.denmaImportStart(c, &opts[i]); err != nil {
			unrecord()
			return true, err
		}
		ids = append(ids, opts[i].DenmaImportID)
	}
	sess, err := a.importer.NewSession(opts[0])
	if err != nil {
		unrecord()
		return true, echo.NewHTTPError(http.StatusInternalServerError, a.i18n.Ts("import.errorStarting", "error", err.Error()))
	}
	sess.DenmaPass(len(parts) > 1, total, opt.Filename)
	upload.loading = true
	files := upload.paths
	go func() {
		defer func() {
			for _, p := range files {
				os.RemoveAll(p)
			}
		}()
		for i := range parts {
			go sess.LoadCSV(paths[i], ',')
			sess.Start()
			if i == len(parts)-1 {
				return
			}
			next, err := a.importer.DenmaNextSession(sess, opts[i+1])
			if err != nil {
				sess.DenmaEndStopped()
				return
			}
			sess = next
			sess.DenmaPass(i+1 < len(parts)-1, total, opt.Filename)
		}
	}()
	return true, c.JSON(http.StatusOK, okResp{a.importer.GetStats()})
}

// denmaMCWrite writes a Mailchimp export's file as the importer's columns at path; its rows.
func denmaMCWrite(part denmaMCPart, path string) (int, error) {
	r, _, err := subimporter.DenmaUTF8Reader(part.open)
	if err != nil {
		return 0, fmt.Errorf("%s", denmaImportReadError(part.name, err))
	}
	defer r.Close()
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return 0, err
	}
	defer out.Close()
	w := &denmaLineCounter{w: out}
	if err := subimporter.DenmaMailchimpCSV(r, w, ','); err != nil {
		return 0, fmt.Errorf("%s", denmaImportReadError(part.name, err))
	}
	return max(w.lines-1, 0), nil
}

// denmaLineCounter counts the lines written through it.
type denmaLineCounter struct {
	w     io.Writer
	lines int
}

func (c *denmaLineCounter) Write(p []byte) (int, error) {
	for _, b := range p {
		if b == '\n' {
			c.lines++
		}
	}
	return c.w.Write(p)
}
