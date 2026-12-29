package arrivals_test

import (
	"context"
	"testing"

	"github.com/laincat/veneracat-core/arrivals"
)

func TestRawSourceBeforeNormalization(t *testing.T) {
	for _, tc := range []struct {
		raw            string
		video, partial bool
	}{
		{`{"id":9007199254740993,"chapters":[{"id":9007199254740993}]}`, false, false},
		{`{"id":9007199254740992,"chapters":[{"id":1}]}`, false, true},
		{`{"chapters":[{"id":"first"},{"id":true}]}`, false, true},
		{`{"chapters":[]}`, false, false},
		{`{"chapters":null}`, false, true},
		{`{"chapters":[{"id":1}],"totalPages":2}`, false, true},
		{`{"chapters":[{"id":1},{"id":2}],"totalPages":2,"complete":true}`, false, false},
		{`{"lines":[]}`, true, false},
		{`{"lines":[{"id":"line0","episodes":[{"id":1}]}]}`, true, false},
		{`{"lines":[{"episodes":[{"id":1}]}]}`, true, true},
		{`{"lines":[{"id":"a","episodes":[{"id":1}]},{"id":"b","episodes":[]}]}`, true, true},
		{`{"lines":[{"id":"a","hasMore":true,"episodes":[{"id":1}]}]}`, true, true},
		{`{"lines":[{"id":"a","episodes":[{"id":1},{}]}]}`, true, true},
		{`not json`, false, true},
	} {
		parent := context.Background()
		ctx := arrivals.Observe(parent)
		arrivals.CheckSource(ctx, []byte(tc.raw), tc.video, "9007199254740993")
		if arrivals.Partial(ctx) != tc.partial || arrivals.Partial(parent) {
			t.Fatalf("unexpected completeness %s", tc.raw)
		}
	}
}
