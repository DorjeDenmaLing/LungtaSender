package models

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

func TestDenmaKeepMSO(t *testing.T) {
	for in, want := range map[string]string{
		`<!--[if mso]><b>o</b><![endif]-->`:               `{{ Safe "<!--[if mso]>" }}<b>o</b>{{ Safe "<![endif]-->" }}`,
		`<!--[if !mso]><!--><b>w</b><!--<![endif]-->`:     `{{ Safe "<!--[if !mso]><!-->" }}<b>w</b>{{ Safe "<!--<![endif]-->" }}`,
		`<!--[IF gte mso 9]>x<![ENDIF]-->`:                `{{ Safe "<!--[IF gte mso 9]>" }}x{{ Safe "<![ENDIF]-->" }}`,
		`{{ Safe "<!--[if !mso]><!-->" }}<link>`:          `{{ Safe "<!--[if !mso]><!-->" }}<link>`,
		`{{ Safe "\x3c!--[if mso]\x3e" }}<v:rect>`:        `{{ Safe "\x3c!--[if mso]\x3e" }}<v:rect>`,
		`<!-- a comment --><p>{{ .Subscriber.Name }}</p>`: `<!-- a comment --><p>{{ .Subscriber.Name }}</p>`,
	} {
		if got := DenmaKeepMSO(in); got != want {
			t.Errorf("%s:\n got %s\nwant %s", in, got, want)
		}
	}
}

// The comments reach the output; what's between them is escaped as before.
func TestDenmaKeepMSORendered(t *testing.T) {
	body := `<head><!--[if mso]><noscript><xml xmlns:o="urn:schemas-microsoft-com:office:office"><o:OfficeDocumentSettings><o:AllowPNG/></o:OfficeDocumentSettings></xml></noscript><![endif]--></head>` +
		`<body><!--[if mso]><i style="letter-spacing: 12px;mso-font-width:-100%" hidden>&nbsp;</i><![endif]-->{{ .Name }}<!-- note --></body>`
	funcs := template.FuncMap{"Safe": func(s string) template.HTML { return template.HTML(s) }}
	render := func(src string) string {
		tpl := template.Must(template.New("t").Funcs(funcs).Parse(src))
		var b bytes.Buffer
		if err := tpl.Execute(&b, map[string]string{"Name": "<x>"}); err != nil {
			t.Fatal(err)
		}
		return b.String()
	}
	if got := render(body); strings.Contains(got, "[if mso]") {
		t.Fatalf("html/template kept the comments without DenmaKeepMSO: %s", got)
	}
	got := render(DenmaKeepMSO(body))
	for _, want := range []string{
		`<!--[if mso]><noscript><xml xmlns:o="urn:schemas-microsoft-com:office:office"><o:OfficeDocumentSettings><o:AllowPNG/></o:OfficeDocumentSettings></xml></noscript><![endif]-->`,
		`<!--[if mso]><i style="letter-spacing: 12px;mso-font-width:-100%" hidden>&nbsp;</i><![endif]-->&lt;x&gt;`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s\nin %s", want, got)
		}
	}
	if strings.Contains(got, "note") {
		t.Errorf("an ordinary comment was kept: %s", got)
	}
}
