package mobile

import (
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
)

// The source itself numbers its calls. Keep the key and work ID constant
// across old, observed and old calls. Any extra detail call shifts the next
// ordinal, including a retry after a partial result or a reducer invocation.
func TestShelfDetailSingleSourceInvocation(t *testing.T) {
	c := newCore(t, novelTestHost())
	for _, tc := range []struct {
		kind, typ, key, script string
		load                   func(int64, string, string) (string, error)
	}{
		{"novel", "novel-js", "count_book", `class CounterBook extends NovelSource {
		 name="Book"; key="count_book"; version="1.0.0"
		 calls=0
		 async detail(id) {
		   const n=++this.calls
		   return {id,title:id+":"+n,chapters:n%2 ? [{id:"one"}] : [{id:"one"},{}]}
		 }
		}`, c.NovelDetail},
		{"video", "video-js", "count_video", `class CounterShow extends VideoSource {
		 name="Show"; key="count_video"; version="1.0.0"
		 calls=0
		 video={loadInfo:async id=>{
		   const n=++this.calls
		   return {title:id+":"+n,lines:[{id:"main",episodes:n%2 ? [{id:"one"}] : [{id:"one"},{}]}]}
		 }}
		}`, c.VideoDetails},
	} {
		if _, err := c.Install(c.NewCall(), tc.typ, tc.script, "file", "", ""); err != nil {
			t.Fatal(err)
		}
		const work = "9007199254740993/a"
		for index, observe := range []bool{false, true, true, false, false} {
			id := c.NewCall()
			if observe && c.ObserveShelfDetail(strconv.FormatInt(id, 10)) != "ok" {
				t.Fatal("observation not registered")
			}
			raw, err := tc.load(id, tc.key, work)
			if err != nil {
				t.Fatal(err)
			}
			var d struct {
				ID, Title string
				Partial   *bool
			}
			if err := json.Unmarshal([]byte(raw), &d); err != nil {
				t.Fatal(err)
			}
			ordinal := index + 1
			if d.ID != work || d.Title != fmt.Sprintf("%s:%d", work, ordinal) || (d.Partial != nil) != (observe && ordinal%2 == 0) || (d.Partial != nil && !*d.Partial) {
				t.Fatal(raw)
			}
			if observe {
				input, _ := json.Marshal(map[string]string{"scope": "test", "kind": tc.kind, "item": work, "detail": raw, "action": "catalog"})
				if c.ShelfArrivals(string(input)) == "" {
					t.Fatal("reducer failed")
				}
			}
			t.Logf("%s requested=%d source=%s observe=%t partial=%t", tc.kind, ordinal, d.Title, observe, d.Partial != nil)
		}
	}
}
