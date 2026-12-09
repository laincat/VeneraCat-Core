package library

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	core "github.com/laincat/veneracat-core/gohost"
)

// The index listing handed to a client must carry the selfHosted hint: a
// source the user runs themselves can only be installed by hand, and the
// client cannot tell which ones those are if the flag is dropped here.
func TestIndexFromCarriesSelfHosted(t *testing.T) {
	c, err := core.Open(core.Options{DataDir: filepath.Join(t.TempDir(), "data"), AppVersion: "1.0.0"})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	lib := New(c)

	body := []byte(`[
	  {"name":"Mine","key":"mine","version":"1","fileName":"mine.js","selfHosted":true},
	  {"name":"Public","key":"public","version":"1","fileName":"public.js"}
	]`)
	idx, rows, err := lib.IndexFrom(body, "https://h.test/index.json")
	if err != nil {
		t.Fatal(err)
	}
	if !idx.Entries[0].SelfHosted || idx.Entries[1].SelfHosted {
		t.Fatalf("index entries = %+v", idx.Entries)
	}
	if !rows[0].SelfHosted {
		t.Fatalf("row lost the flag: %+v", rows[0])
	}

	// The same rows as the client receives them over the JSON bridge.
	out, err := json.Marshal(rows)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"key":"mine","version":"1"`) ||
		!strings.Contains(string(out), `"selfHosted":true`) {
		t.Fatalf("rows JSON = %s", out)
	}
	if strings.Count(string(out), `"selfHosted"`) != 1 {
		t.Fatalf("selfHosted should be omitted when false: %s", out)
	}
}
