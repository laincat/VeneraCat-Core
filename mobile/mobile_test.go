package mobile

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeHost plays the Swift side: it answers HTTP from a route table and
// keeps data in memory.
type fakeHost struct {
	mu        sync.Mutex
	routes    map[string]string
	data      map[string]string
	logs      []string
	verified  int
	cancelled []int64
	panicHTTP bool
	slowHTTP  chan struct{}
}

func (h *fakeHost) HTTP(reqJSON string) (string, error) {
	if h.panicHTTP {
		panic("swift side blew up")
	}
	if h.slowHTTP != nil {
		<-h.slowHTTP
	}
	var r wireRequest
	if err := json.Unmarshal([]byte(reqJSON), &r); err != nil {
		return "", err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	for prefix, body := range h.routes {
		if strings.HasPrefix(r.URL, prefix) {
			out, _ := json.Marshal(wireResponse{Status: 200, Headers: http.Header{"Content-Type": {"text/html"}},
				BodyBase64: base64.StdEncoding.EncodeToString([]byte(body)), FinalURL: r.URL})
			return string(out), nil
		}
	}
	if strings.HasPrefix(r.URL, "https://cf.test/") {
		if h.verified > 0 && r.Headers.Get("User-Agent") == "WKWebView/1" {
			out, _ := json.Marshal(wireResponse{Status: 200, BodyBase64: base64.StdEncoding.EncodeToString([]byte("ok"))})
			return string(out), nil
		}
		out, _ := json.Marshal(wireResponse{Status: 503, Headers: http.Header{"Server": {"cloudflare"}},
			BodyBase64: base64.StdEncoding.EncodeToString([]byte("<script>window._cf_chl_opt={}</script>"))})
		return string(out), nil
	}
	return "", errors.New("offline: " + r.URL)
}

func (h *fakeHost) Verify(string) (string, error) {
	h.mu.Lock()
	h.verified++
	h.mu.Unlock()
	return `{"userAgent":"WKWebView/1"}`, nil
}

func (h *fakeHost) LoadData(k, d string) (string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.data[k+"/"+d], nil
}
func (h *fakeHost) SaveData(k, d, v string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.data[k+"/"+d] = v
	return nil
}
func (h *fakeHost) DeleteData(k, d string) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.data, k+"/"+d)
	return nil
}
func (h *fakeHost) LoadSetting(string, string) (string, error) { return "", nil }
func (h *fakeHost) IsLogged(string) bool                       { return false }
func (h *fakeHost) CancelHTTP(id int64) {
	h.mu.Lock()
	h.cancelled = append(h.cancelled, id)
	h.mu.Unlock()
}

func (h *fakeHost) Log(level, title, content string) {
	h.mu.Lock()
	h.logs = append(h.logs, level+" "+title+" "+content)
	h.mu.Unlock()
}

func newCore(t *testing.T, h *fakeHost) *Core {
	t.Helper()
	c, err := New(`{"appVersion":"1.6.0","locale":"zh_CN","platform":"ios","defaultUserAgent":"VC/1"}`, h)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return c
}

const comic = `
class Mini extends ComicSource {
    name = "Mini"; key = "mini"; version = "1.0.0"
    search = {
        load: async (keyword, options, page) => {
            const res = await Network.get("https://mini.test/s?q=" + keyword, {})
            const doc = new HtmlDocument(res.body)
            const comics = doc.querySelectorAll("a").map(a => new Comic({id: a.attributes.href, title: a.text}))
            doc.dispose()
            this.saveData("last", {q: keyword, big: 12345678901234567890n})
            return {comics, maxPage: 1}
        }
    }
    comic = { loadInfo: async (id) => { const r = await Network.get("https://cf.test/" + id, {}); return {title: r.body} } }
}
`

func TestEndToEndComic(t *testing.T) {
	h := &fakeHost{routes: map[string]string{"https://mini.test/s": `<a href="c1">One</a><a href="c2">Two</a>`}, data: map[string]string{}}
	c := newCore(t, h)
	if _, err := c.Install(0, "comic", comic, "file", "", ""); err != nil {
		t.Fatal(err)
	}
	out, err := c.CallComic(c.NewCall(), "mini", "search.load", `["kw", [], 1]`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"title":"Two"`) {
		t.Fatalf("search = %s", out)
	}
	if got := h.data["mini/last"]; got != `{"q":"kw","big":12345678901234567890}` {
		t.Fatalf("stored = %s", got)
	}
	// Cloudflare: Core asks the host to verify, then retries with its UA.
	out, err = c.CallComic(0, "mini", "comic.loadInfo", `["x"]`)
	if err != nil || out != `{"title":"ok"}` || h.verified != 1 {
		t.Fatalf("cf = %s, %v, verified %d", out, err, h.verified)
	}
	if ok, _ := c.HasComic("mini", "search.load"); !ok {
		t.Fatal("HasComic")
	}
	list, _ := c.Plugins()
	if strings.Contains(list, "Network.get") {
		t.Fatal("Plugins() leaks script bodies")
	}
	recs, _ := c.Records()
	if !strings.Contains(recs, "Network.get") {
		t.Fatal("Records() must include bodies for persistence")
	}
	// Restore into a fresh Core.
	c2 := newCore(t, h)
	failed, err := c2.Restore(recs)
	if err != nil || failed != "{}" {
		t.Fatalf("restore = %s, %v", failed, err)
	}
	if _, err := c2.CallComic(0, "mini", "search.load", `["kw", [], 1]`); err != nil {
		t.Fatal(err)
	}
}

func TestEndToEndVideo(t *testing.T) {
	h := &fakeHost{routes: map[string]string{}, data: map[string]string{}}
	c := newCore(t, h)
	rule, err := os.ReadFile(filepath.Join("..", "video", "kazumi", "testdata", "rules", "AGE.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Install(0, "kazumi-rule", string(rule), "", "", ""); err != nil {
		t.Fatal(err)
	}
	play, err := c.VideoPlay(0, "kz_AGE", "x", "road0", "https://www.age.test/play/1-1.html")
	if err != nil || !strings.Contains(play, `"sniff":{"page":"https://www.age.test/play/1-1.html"`) {
		t.Fatalf("play = %s, %v", play, err)
	}
	if _, err := c.EnableBuiltin("builtin_hongguo"); err != nil {
		t.Fatal(err)
	}
	cats, _ := c.VideoCategories("builtin_hongguo")
	if !strings.Contains(cats, "real-drama") {
		t.Fatalf("categories = %s", cats)
	}
	if _, err := c.VideoSearch(0, "missing", "x", ""); err == nil {
		t.Fatal("missing plugin")
	}
}

func TestIndexesAndBackup(t *testing.T) {
	c := newCore(t, &fakeHost{data: map[string]string{}})
	out, err := c.ParseComicIndex(`[{"name":"A","key":"a","version":"1","fileName":"a.js"}]`, "https://h.test/index.json")
	if err != nil || !strings.Contains(out, `"url":"https://h.test/a.js"`) {
		t.Fatalf("comic index = %s, %v", out, err)
	}
	out, err = c.ParseVideoIndex(`{"$schema":"vcvideo/1","name":"n","plugins":[]}`, "https://h.test/vcvideo.json")
	if err != nil || !strings.Contains(out, `"name":"n"`) {
		t.Fatalf("video index = %s, %v", out, err)
	}
	// A minimal backup: appdata only.
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	fw, _ := w.Create("appdata.json")
	fw.Write([]byte(`{"settings":{"theme":"dark","proxy":"x"},"searchHistory":["q"]}`))
	w.Close()
	dir := t.TempDir()
	p := filepath.Join(dir, "data.venera")
	os.WriteFile(p, buf.Bytes(), 0o600)
	out, err = c.ReadBackup(p, dir, `[]`)
	if err != nil || !strings.Contains(out, `"settingKeys":["theme"]`) {
		t.Fatalf("backup = %s, %v", out, err)
	}
	plan, err := c.PlanBackup(p, dir, `[]`, `{"settings":true,"searchHistory":true}`)
	if err != nil || !strings.Contains(plan, `"theme":"dark"`) || strings.Contains(plan, "proxy") {
		t.Fatalf("plan = %s, %v", plan, err)
	}
}

func TestHostPanicAndCancellation(t *testing.T) {
	h := &fakeHost{data: map[string]string{}, panicHTTP: true}
	c := newCore(t, h)
	src := `class P extends ComicSource { name = "P"; key = "p"; version = "1"
	  async go() { try { await Network.get("https://x.test/", {}); return "no" } catch (e) { return "caught" } } }`
	if _, err := c.Install(0, "comic", src, "", "", ""); err != nil {
		t.Fatal(err)
	}
	// A panic in the host's HTTP is reported to the script, not fatal.
	if out, err := c.CallComic(0, "p", "go", "[]"); err != nil || out != `"caught"` {
		t.Fatalf("out = %s, %v", out, err)
	}
	// Cancelling a call tells the host to abort its request.
	h.panicHTTP = false
	h.slowHTTP = make(chan struct{})
	defer close(h.slowHTTP)
	id := c.NewCall()
	done := make(chan error, 1)
	go func() {
		_, err := c.CallComic(id, "p", "go", "[]")
		done <- err
	}()
	time.Sleep(100 * time.Millisecond)
	c.Cancel(id)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("cancelled call did not return")
	}
}

func TestBadInputDoesNotPanic(t *testing.T) {
	c := newCore(t, &fakeHost{data: map[string]string{}})
	calls := []func() error{
		func() error { _, err := c.CallComic(0, "", "", "not json"); return err },
		func() error { _, err := c.Restore("{"); return err },
		func() error { _, err := c.PlanBackup("/nonexistent", "", "x", "{"); return err },
		func() error { _, err := c.ReadBackup("", "", ""); return err },
		func() error { _, err := c.VideoPlay(0, "", "", "", ""); return err },
		func() error { _, err := c.Install(0, "nope", "", "", "", ""); return err },
		func() error { _, err := c.ParseComicIndex("", ""); return err },
	}
	for i, f := range calls {
		if err := f(); err == nil {
			t.Errorf("call %d accepted bad input", i)
		}
	}
	if _, err := New("{bad", &fakeHost{}); err == nil {
		t.Error("bad config accepted")
	}
	if _, err := New("{}", nil); err == nil {
		t.Error("nil host accepted")
	}
}

func TestCancelReachesHost(t *testing.T) {
	h := &fakeHost{data: map[string]string{}, slowHTTP: make(chan struct{})}
	defer close(h.slowHTTP)
	c := newCore(t, h)
	src := "class P extends ComicSource { name = 'P'; key = 'p'; version = '1'\n async go() { await Network.get('https://x.test/', {}); return 1 } }"
	if _, err := c.Install(0, "comic", src, "", "", ""); err != nil {
		t.Fatal(err)
	}
	id := c.NewCall()
	go c.CallComic(id, "p", "go", "[]")
	time.Sleep(100 * time.Millisecond)
	c.Cancel(id)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		h.mu.Lock()
		n := len(h.cancelled)
		h.mu.Unlock()
		if n > 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("cancelling the call did not reach Host.CancelHTTP")
}

func TestPluginsJSONCarriesAttribution(t *testing.T) {
	c := newCore(t, &fakeHost{data: map[string]string{}})
	src := "class A extends ComicSource { name = 'A'; key = 'a1'; version = '1'; author = 'Alice'; homepage = 'https://a.test' }"
	if _, err := c.Install(0, "comic", src, "", "", ""); err != nil {
		t.Fatal(err)
	}
	out, err := c.Plugins()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, `"attribution":{"authors":[{"name":"Alice"}],"homepage":"https://a.test"}`) {
		t.Fatalf("plugins JSON = %s", out)
	}
}
