package subimporter

// denma: reads a Mailchimp audience export's CSV as the importer's columns.

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"log"
	"regexp"
	"slices"
	"strings"
	"time"
)

// The kinds of file in a Mailchimp export.
const (
	DenmaMailchimpSubscribed   = "subscribed"
	DenmaMailchimpUnsubscribed = "unsubscribed"
	DenmaMailchimpCleaned      = "cleaned"
)

// Mailchimp's columns the importer reads itself; the rest become mailchimp_* attributes.
const (
	denmaMCEmail = "Email Address"
	denmaMCFirst = "First Name"
	denmaMCLast  = "Last Name"
	denmaMCTags  = "TAGS"
)

var reDenmaMCKey = regexp.MustCompile(`[^a-z0-9]+`)

// DenmaMailchimpKind is the kind of Mailchimp export a header is, or "" if it isn't one.
func DenmaMailchimpKind(hdr []string) string {
	h := make([]string, len(hdr))
	for i, c := range hdr {
		h[i] = strings.TrimSpace(strings.TrimPrefix(c, "\uFEFF"))
	}
	for _, c := range []string{denmaMCEmail, "MEMBER_RATING", "OPTIN_TIME", "LEID", "EUID"} {
		if !slices.Contains(h, c) {
			return ""
		}
	}
	switch {
	case slices.Contains(h, "CLEAN_TIME"):
		return DenmaMailchimpCleaned
	case slices.Contains(h, "UNSUB_REASON"), slices.Contains(h, "UNSUB_CAMPAIGN_ID"):
		return DenmaMailchimpUnsubscribed
	}
	return DenmaMailchimpSubscribed
}

// DenmaMailchimpHeader is the kind of Mailchimp export r's first line is, or "", and r unread.
func DenmaMailchimpHeader(r io.Reader, delim rune) (string, io.Reader) {
	br := denmaSkipBOM(r)
	head, _ := br.Peek(64 << 10)
	if i := bytes.IndexByte(head, '\n'); i >= 0 {
		head = head[:i]
	}
	rd := csv.NewReader(bytes.NewReader(head))
	rd.Comma, rd.LazyQuotes = delim, true
	hdr, err := rd.Read()
	if err != nil {
		return "", br
	}
	return DenmaMailchimpKind(hdr), br
}

// denmaSkipBOM reads r without the byte order mark it may start with.
func denmaSkipBOM(r io.Reader) *bufio.Reader {
	br := bufio.NewReaderSize(r, 64<<10)
	if b, _ := br.Peek(3); bytes.Equal(b, []byte{0xEF, 0xBB, 0xBF}) {
		br.Discard(3)
	}
	return br
}

// DenmaMailchimpCSV writes a Mailchimp export's CSV from r to w as email, first_name, last_name and attributes.
func DenmaMailchimpCSV(r io.Reader, w io.Writer, delim rune) error {
	rd := csv.NewReader(denmaSkipBOM(r))
	rd.Comma, rd.FieldsPerRecord, rd.LazyQuotes = delim, -1, true
	hdr, err := rd.Read()
	if err != nil {
		return err
	}
	kind := DenmaMailchimpKind(hdr)
	col := map[string]int{}
	keys := make([]string, len(hdr))
	for i, h := range hdr {
		h = strings.TrimSpace(strings.TrimPrefix(h, "\uFEFF"))
		if _, ok := col[h]; !ok {
			col[h] = i
		}
		if k := strings.Trim(reDenmaMCKey.ReplaceAllString(strings.ToLower(h), "_"), "_"); k != "" {
			keys[i] = "mailchimp_" + k
		}
	}

	cw := csv.NewWriter(w)
	cw.Comma = delim
	if err := cw.Write([]string{"email", "first_name", "last_name", "attributes"}); err != nil {
		return err
	}
	for {
		rec, err := rd.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		get := func(name string) string {
			if i, ok := col[name]; ok && i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		attribs := map[string]any{}
		for i, v := range rec {
			if i >= len(keys) || keys[i] == "" || strings.TrimSpace(v) == "" {
				continue
			}
			switch strings.TrimSpace(strings.TrimPrefix(hdr[i], "\uFEFF")) {
			case denmaMCEmail, denmaMCFirst, denmaMCLast, denmaMCTags:
				continue
			}
			if _, ok := attribs[keys[i]]; !ok {
				attribs[keys[i]] = strings.TrimSpace(v)
			}
		}
		if tags := denmaMailchimpTags(get(denmaMCTags)); len(tags) > 0 {
			attribs["tags"] = tags
		}
		switch kind {
		case DenmaMailchimpSubscribed:
			at := get("CONFIRM_TIME")
			if at == "" {
				at = get("OPTIN_TIME")
			}
			if at != "" {
				src := "Mailchimp"
				if s := get("SOURCE"); s != "" {
					src += ": " + s
				}
				attribs["consent_at"], attribs["consent_source"] = at, src
			}
		case DenmaMailchimpUnsubscribed:
			if at := get("UNSUB_TIME"); at != "" {
				attribs["unsubscribed_at"] = at
			}
		case DenmaMailchimpCleaned:
			if at := get("CLEAN_TIME"); at != "" {
				attribs["bounced_at"] = at
			}
		}
		b, err := json.Marshal(attribs)
		if err != nil {
			return err
		}
		if err := cw.Write([]string{get(denmaMCEmail), get(denmaMCFirst), get(denmaMCLast), string(b)}); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// denmaMailchimpTags reads Mailchimp's TAGS field: quoted names, separated by commas.
func denmaMailchimpTags(v string) []string {
	if v == "" {
		return nil
	}
	rd := csv.NewReader(strings.NewReader(v))
	rd.LazyQuotes, rd.TrimLeadingSpace = true, true
	rec, err := rd.Read()
	if err != nil {
		rec = strings.Split(v, ",")
	}
	out := []string{}
	for _, t := range rec {
		if t = strings.TrimSpace(strings.Trim(strings.TrimSpace(t), `"`)); t != "" {
			out = append(out, t)
		}
	}
	return out
}

// DenmaMailchimpReader is r's Mailchimp export as the importer's columns; closing it ends the reading.
func DenmaMailchimpReader(r io.Reader, delim rune) io.ReadCloser {
	pr, pw := io.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		pw.CloseWithError(DenmaMailchimpCSV(r, pw, delim))
	}()
	return denmaPipe{pr, done}
}

// denmaPipe is a pipe's reading end whose Close waits for its writer to stop.
type denmaPipe struct {
	*io.PipeReader
	done chan struct{}
}

func (p denmaPipe) Close() error {
	err := p.PipeReader.Close()
	<-p.done
	return err
}

// denmaPass is a session that's one of an import's files.
type denmaPass struct {
	denmaMore  bool          // more files follow: the import goes on after it
	denmaTotal int           // all its files' rows, or 0
	denmaBuf   *bytes.Buffer // its import's log, which tells it from a later import
}

// DenmaPass makes s one of an import's files: more if others follow, total their rows, the import named name.
func (s *Session) DenmaPass(more bool, total int, name string) {
	s.denmaMore, s.denmaTotal = more, total
	s.im.Lock()
	if s.denmaBuf == nil {
		s.denmaBuf = s.im.status.logBuf
	}
	if s.im.status.logBuf == s.denmaBuf {
		s.im.status.Name = name
	}
	s.im.Unlock()
}

// denmaPassEnd ends a session's rows; true if more files follow, and the import goes on.
func (s *Session) denmaPassEnd(started time.Time) bool {
	s.denmaAfterImport(started)
	return s.denmaMore
}

func (s *Session) denmaTotalOf(n int) int {
	if s.denmaTotal > 0 {
		return s.denmaTotal
	}
	return n
}

// DenmaNextSession is the session of the file after prev's in its import: status, count and log go on.
func (im *Importer) DenmaNextSession(prev *Session, opt SessionOpt) (*Session, error) {
	im.Lock()
	buf := im.status.logBuf
	if im.status.Status != StatusImporting || buf != prev.denmaBuf {
		im.Unlock()
		return nil, errors.New("the import isn't running")
	}
	im.Unlock()

	s := &Session{
		im:       im,
		log:      log.New(buf, "", log.Ldate|log.Ltime|log.Lmicroseconds|log.Lshortfile),
		subQueue: make(chan SubReq, commitBatchSize),
		opt:      opt,
	}
	s.denmaBuf = buf
	s.log.Printf("processing '%s'", opt.Filename)
	return s, nil
}

// DenmaEndStopped finishes s's import if it was stopped between its files, as Start finishes a stopped one.
func (s *Session) DenmaEndStopped() {
	s.im.Lock()
	stopped := s.im.status.Status == StatusStopping && s.im.status.logBuf == s.denmaBuf
	if stopped {
		s.im.status.Status = StatusFinished
	}
	s.im.Unlock()
	if stopped {
		s.im.sendNotif(StatusFinished)
	}
}
