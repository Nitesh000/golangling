package regextext

import (
	"maps"
	"testing"
)

func TestParseEnv(t *testing.T) {
	got := ParseEnv("# database\nHOST = localhost\n\nURL=http://x?a=b\nnonsense\nEMPTY=\n")
	want := map[string]string{"HOST": "localhost", "URL": "http://x?a=b", "EMPTY": ""}
	if !maps.Equal(got, want) {
		t.Errorf("ParseEnv\n got %q\nwant %q", got, want)
	}
}

func TestHideEmails(t *testing.T) {
	for in, want := range map[string]string{
		"login by ada.l+go@example.com ok": "login by ***@example.com ok",
		"a@b.org, c@d.co.uk.":              "***@b.org, ***@d.co.uk.",
		"meet @ 5pm":                       "meet @ 5pm",
	} {
		if got := HideEmails(in); got != want {
			t.Errorf("HideEmails(%q)\n got %q\nwant %q", in, got, want)
		}
	}
}
