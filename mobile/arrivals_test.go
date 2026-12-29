package mobile

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

func TestShelfObservationIsPerReservation(t *testing.T) {
	c := newCore(t, novelTestHost())
	for _, tc := range []struct {
		typ, fixture, key string
		detail            func(int64, string, string) (string, error)
	}{
		{"novel-js", strings.Replace(novelFixture, `id: "ch2"`, `id: ""`, 1), "mobile_novel", c.NovelDetail},
		{"video-js", `class ShelfVideo extends VideoSource {
			name = "Shelf Video"; key = "mobile_video"; version = "1.0.0"
			video = {loadInfo: async () => new VideoDetails({title:"Clip",hasMore:true,lines:[{id:"a",episodes:[{id:"e1",title:"one"}]}]})}
		}`, "mobile_video", c.VideoDetails},
	} {
		if _, err := c.Install(c.NewCall(), tc.typ, tc.fixture, "file", "", ""); err != nil {
			t.Fatal(err)
		}
		call := c.NewCall()
		token := strconv.FormatInt(call, 10)
		if c.ObserveShelfDetail(token) != "ok" {
			t.Fatal("no reservation")
		}
		legacy, err := tc.detail(c.NewCall(), tc.key, "n1")
		if err != nil || strings.Contains(legacy, `"partial"`) {
			t.Fatalf("legacy changed: %s %v", legacy, err)
		}
		observed, err := tc.detail(call, tc.key, "n1")
		if err != nil || observed != `{"partial":true,`+legacy[1:] {
			t.Fatalf("partial not reported: %s %v", observed, err)
		}
		if c.ObserveShelfDetail(token) != "" {
			t.Fatal("reservation leaked")
		}
	}
	id := c.NewCall()
	c.Cancel(id)
	if c.ObserveShelfDetail(strconv.FormatInt(id, 10)) != "" {
		t.Fatal("observed cancelled call")
	}
	c.endCall(id)
}

func TestShelfArrivalsContract(t *testing.T) {
	// No initialized host, network, plugin, call ID or authorization required.
	c := &Core{}
	var method func(string) string = c.ShelfArrivals
	for _, bad := range []string{"", `{}`, `{"action":"catalog","scope":"A","kind":"comic","item":"1","state":"invalid"}`} {
		if got := method(bad); got != "" {
			t.Fatalf("bad request returned %q", got)
		}
	}
	req := map[string]string{"action": "catalog", "kind": "comic", "item": "1", "scope": "A"}
	for i, detail := range []string{`{"title":"A","chapters":{"1":"one"}}`, `{"title":"A","chapters":{"1":"one","2":"two"}}`, `{"title":"A","chapters":{}}`} {
		req["detail"] = detail
		b, _ := json.Marshal(req)
		out := method(string(b))
		var response struct {
			State string          `json:"state"`
			Count json.RawMessage `json:"count"`
		}
		if json.Unmarshal([]byte(out), &response) != nil || response.State == "" || string(response.Count) != []string{"0", "1", "null"}[i] {
			t.Fatalf("invalid Swift response %s", out)
		}
		req["state"] = response.State
	}
}
