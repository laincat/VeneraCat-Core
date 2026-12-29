package mobile

import (
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/laincat/veneracat-core/novel"
	"github.com/laincat/veneracat-core/video"
)

const arrivalNovel = `class ObservedBook extends NovelSource {
 name = "Book"; key = "observed_book"; version = "1.0.0"
 constructor() {
   super()
   this.adapter = LNReaderAdapter.attach(this, function(require, exports) {
     exports.default = {
       async parseNovel(id) {
         const totalPages = id === 'over' ? 51 : (id === 'limit' ? 50 : 2)
         if (id === 'empty') return {name:'Book',path:id,chapters:[]}
         return {name:'Book',path:id,totalPages,chapters:[]}
       },
       async parsePage(id, page) {
         if (page === '2') {
           if (id === 'throw') throw new Error('page failed')
           if (id === 'missing') return null
           if (id === 'short') return {chapters:[]}
           if (id === 'lost') return {chapters:[{name:'no path'}, {path:'end'}]}
           if (id === 'invalid') return {chapters:[{path:true}]}
           if (id === 'more') return {hasMore:true,chapters:[{path:'last'}]}
         }
         return {chapters:[{path:'unit'+page,name:'Chapter '+page}]}
       }
     }
   })
   this.noPages = LNReaderAdapter.attach(this, function(require, exports) {
     exports.default = { parseNovel: async id => ({path:id,name:'Book',totalPages:2,chapters:[{path:'one'}]}) }
   })
 }
 detail(id) {return (id === 'unavailable' ? this.noPages : this.adapter).detail(id)}
}`

const arrivalVideo = `class ObservedVideo extends VideoSource {
 name = "Video"; key = "observed_video"; version = "1.0.0"
 video = {loadInfo: async id => {
   const line = {episodes:[{id:'ep', title:'First'}]}
   if (id !== 'generated') line.id = 'line0'
   if (id === 'lost') line.episodes.push({title:'no ID'})
   return new VideoDetails({title:'Show', lines:id === 'empty' ? [] : [line]})
 }}
}`

func arrivalCore(t *testing.T) *Core {
	t.Helper()
	c := newCore(t, novelTestHost())
	for typ, body := range map[string]string{"novel-js": arrivalNovel, "video-js": arrivalVideo} {
		if _, err := c.Install(c.NewCall(), typ, body, "file", "", ""); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func TestShelfDetailCompatibilityAndPageBound(t *testing.T) {
	c := arrivalCore(t)
	for _, tc := range []struct {
		id             string
		n              int
		video, partial bool
	}{
		{"merged", 2, false, false}, {"limit", 50, false, false}, {"over", 50, false, true},
		{"missing", 1, false, true}, {"short", 1, false, true}, {"unavailable", 1, false, true},
		{"lost", 2, false, true}, {"invalid", 2, false, true}, {"more", 2, false, true}, {"empty", 0, false, false},
		{"good", 1, true, false}, {"generated", 1, true, true}, {"lost", 1, true, true}, {"empty", 0, true, false},
	} {
		key, detail := "observed_book", c.NovelDetail
		if tc.video {
			key, detail = "observed_video", c.VideoDetails
		}
		legacy, err := detail(c.NewCall(), key, tc.id)
		if err != nil || strings.Contains(legacy, `"partial"`) {
			t.Fatalf("legacy %s %s: %s %v", key, tc.id, legacy, err)
		}
		id := c.NewCall()
		if c.ObserveShelfDetail(strconv.FormatInt(id, 10)) != "ok" {
			t.Fatal("no reservation")
		}
		out, err := detail(id, key, tc.id)
		want := legacy
		if tc.partial {
			want = `{"partial":true,` + legacy[1:]
		}
		if err != nil || out != want {
			t.Fatalf("%s %s: %s %v", key, tc.id, out, err)
		}
		// Old decoders must still display every available chapter/episode.
		if tc.video {
			var d video.Details
			if json.Unmarshal([]byte(out), &d) != nil || d.ID != tc.id || d.Title != "Show" || len(d.Lines) != tc.n || (tc.n > 0 && (len(d.Lines[0].Episodes) != 1 || d.Lines[0].Episodes[0].ID != "ep")) {
				t.Fatal(out)
			}
		} else {
			var d novel.Detail
			if json.Unmarshal([]byte(out), &d) != nil || d.ID != tc.id || d.Title != "Book" || len(d.Chapters) != tc.n || (tc.n == 50 && d.Chapters[49].ID != "unit50") {
				t.Fatal(out)
			}
		}
	}
}

func TestShelfPageFailureDoesNotSeedOrAffectNextCall(t *testing.T) {
	c := arrivalCore(t)
	call := c.NewCall()
	if c.ObserveShelfDetail(strconv.FormatInt(call, 10)) != "ok" {
		t.Fatal("no reservation")
	}
	if out, err := c.NovelDetail(call, "observed_book", "throw"); err == nil || out != "" {
		t.Fatalf("failed page became detail: %s %v", out, err)
	}
	call = c.NewCall()
	if c.ObserveShelfDetail(strconv.FormatInt(call, 10)) != "ok" {
		t.Fatal("no reservation")
	}
	if out, err := c.NovelDetail(call, "observed_book", "merged"); err != nil || strings.Contains(out, `"partial"`) || !strings.Contains(out, "unit2") {
		t.Fatalf("good call after failure: %s %v", out, err)
	}
}

func TestShelfConcurrentGoodBadAndCancelled(t *testing.T) {
	c := arrivalCore(t)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			call := c.NewCall()
			if c.ObserveShelfDetail(strconv.FormatInt(call, 10)) != "ok" {
				t.Error("no reservation")
				return
			}
			<-start
			key, detail := "observed_book", c.NovelDetail
			if i%2 == 0 {
				key, detail = "observed_video", c.VideoDetails
			}
			scenario := []string{"good", "lost", "cancel"}[i/2%3]
			if scenario == "cancel" {
				c.Cancel(call)
			}
			raw, err := detail(call, key, scenario)
			if scenario == "cancel" {
				if err == nil {
					t.Error("cancel ignored")
				}
				return
			}
			if err != nil || strings.Contains(raw, `"partial":true`) != (scenario == "lost") {
				t.Errorf("%s %s %s %v", key, scenario, raw, err)
			}
		}()
	}
	close(start)
	wg.Wait()
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.reserved) != 0 || len(c.cancels) != 0 {
		t.Fatal("detail reservation leaked")
	}
}
