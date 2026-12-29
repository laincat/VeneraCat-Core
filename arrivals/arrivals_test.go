package arrivals_test

import (
	"strings"
	"testing"

	"github.com/laincat/veneracat-core/arrivals"
)

func apply(t *testing.T, r *arrivals.Request, action, value string, want int) {
	t.Helper()
	r.Action, r.Detail, r.Unit = action, "", ""
	if action == "catalog" {
		r.Detail = value
	}
	if action == "read" {
		r.Unit = value
	}
	got, err := arrivals.Reduce(*r)
	if err != nil || got.State == "" {
		t.Fatalf("%s: %v", action, err)
	}
	count := -1
	if got.Count != nil {
		count = *got.Count
	}
	if count != want {
		t.Fatalf("%s %s: got %d, want %d", action, value, count, want)
	}
	r.State = got.State
}

func TestPartialNeverReplacesTrustedIDsOrErasesPending(t *testing.T) {
	r := arrivals.Request{Scope: "A", Kind: "novel", Item: "n"}
	const first = `{"id":"n","title":"Book","chapters":[{"id":"a"}]}`
	const full = `{"id":"n","title":"Book","totalPages":2,"totalChapters":3,"chapters":[{"id":"a"},{"id":"b"},{"id":"c"}]}`
	const partial = `{"id":"n","title":"Book","partial":true,"chapters":[{"id":"a"},{"id":"other"}]}`
	apply(t, &r, "catalog", partial, -1)
	apply(t, &r, "catalog", `{"id":"n","title":"Book","chapters":[]}`, -1)
	apply(t, &r, "catalog", first, 0)
	apply(t, &r, "catalog", full, 2)
	apply(t, &r, "catalog", partial, -1)
	apply(t, &r, "read", "c", -1)
	r.Action = "inspect"
	if out, err := arrivals.Reduce(r); err != nil || !out.Pending || out.Count != nil {
		t.Fatal("partial erased unread evidence")
	}
	apply(t, &r, "catalog", full, 1)
	apply(t, &r, "catalog", partial, -1)
	apply(t, &r, "read", "b", -1)
	r.Action = "inspect"
	if out, err := arrivals.Reduce(r); err != nil || out.Pending || out.Count != nil {
		t.Fatal("unknown became zero")
	}
	apply(t, &r, "catalog", full, 0)
}

func TestComicLifecycle(t *testing.T) {
	r := arrivals.Request{Scope: "A", Kind: "comic", Item: "9007199254740993"}
	apply(t, &r, "inspect", "", -1)
	apply(t, &r, "catalog", `{"id":9007199254740993,"title":"A","chapters":{"part":{"one":"a","two":"b"}}}`, 0)
	apply(t, &r, "catalog", `{"title":"B","chapters":{"two":"z","one":"y"}}`, 0)
	all := `{"title":"C","chapters":{"one":"1","two":"2","three":"3","four":"4"}}`
	apply(t, &r, "catalog", all, 2)
	apply(t, &r, "catalog", all, 2)
	apply(t, &r, "read", "one", 2)
	apply(t, &r, "read", "four", 1)
	apply(t, &r, "inspect", "", 1)
	apply(t, &r, "catalog", `{"title":"C","chapters":{"two":"2","other":"3"}}`, -1)
	apply(t, &r, "catalog", all, 1)
	apply(t, &r, "read", "three", 0)
	apply(t, &r, "catalog", all, 0)
	if strings.Contains(r.State, "three") || strings.Contains(r.State, r.Item) {
		t.Fatal("raw IDs in checkpoint")
	}
	for _, bad := range []arrivals.Request{{Scope: "B", Kind: r.Kind, Item: r.Item}, {Scope: r.Scope, Kind: "video", Item: r.Item}, {Scope: r.Scope, Kind: r.Kind, Item: "9007199254740992"}} {
		bad.Action, bad.State = "inspect", r.State
		if _, err := arrivals.Reduce(bad); err == nil {
			t.Fatal("cross-work checkpoint accepted")
		}
	}
	r.State += "!"
	if _, err := arrivals.Reduce(r); err == nil {
		t.Fatal("corrupted checkpoint accepted")
	}
}

func TestFirstPartialDoesNotSeed(t *testing.T) {
	r := arrivals.Request{Scope: "A", Kind: "comic", Item: "1"}
	for _, bad := range []string{`null`, `{}`, `{"title":"x","chapters":{}}`, `{"title":"x","chapters":{"a":"A","a":"B"}}`, `{"title":"x","chapters":{"a":"A","b":null}}`, `{"title":"x","chapters":{"g":{"a":"A"},"f":{"a":"A"}}}`, `{"title":"x","chapters":{" ":"A"}}`, `{"title":"x","chapters":{"a":"A"},"hasMore":true}`, `{"title":"x","chapters":{"a":"A"},"totalChapters":2}`, `{"title":"x","id":"2","chapters":{"a":"A"}}`} {
		apply(t, &r, "catalog", bad, -1)
	}
	apply(t, &r, "catalog", `{"title":"x","chapters":{"a":"A","b":"B"}}`, 0)
}

func TestNovelAndEarlyProgress(t *testing.T) {
	r := arrivals.Request{Scope: "A", Kind: "novel", Item: "n"}
	apply(t, &r, "catalog", `{"title":"X","id":"n","chapters":[{"id":"foo"}]}`, 0)
	apply(t, &r, "read", "bar", 0)
	full := `{"title":"X","id":"n","chapters":[{"id":"foo"},{"id":"bar"},{"id":"baz"}]}`
	for _, field := range []string{`"partial":true`, `"complete":false`, `"total":10`, `"next":"cursor"`, `"maxPage":2`} {
		apply(t, &r, "catalog", `{`+field+`,`+full[1:], -1)
	}
	apply(t, &r, "catalog", full, 1)
	apply(t, &r, "catalog", `{"title":"X","id":"n","chapters":[{"id":"foo"},{"id":"foo"}]}`, -1)
	apply(t, &r, "read", "baz", -1)
	apply(t, &r, "catalog", full, 0)
}

func TestVideoRequiresUnambiguousMirrors(t *testing.T) {
	r := arrivals.Request{Scope: "A", Kind: "video", Item: "v"}
	const prefix = `{"id":"v","title":"Show","lines":[`
	const first = `{"id":"a","episodes":[{"id":"e1"}]}`
	const grown = `{"id":"a","episodes":[{"id":"e1"},{"id":"e2"}]}`
	const mirror = `{"id":"b","episodes":[{"id":"e2"},{"id":"e1"}]}`
	apply(t, &r, "catalog", prefix+first+`]}`, 0)
	for _, bad := range []string{first + `,` + mirror, grown + `,` + grown, `{"id":"c","episodes":[{"id":"e1"},{"id":"https://cdn.invalid/play?token=1"}]}`, `{"id":"d","episodes":[{"id":"e1"},{"id":"e1"}]}`} {
		apply(t, &r, "catalog", prefix+bad+`]}`, -1)
	}
	apply(t, &r, "catalog", prefix+grown+`,`+mirror+`]}`, 1)
	apply(t, &r, "catalog", prefix+mirror+`]}`, 1)
	apply(t, &r, "read", "e2", 0)
}
