package arrivals

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
)

// A caller may opt into noticing data discarded by the lenient JS adapters.
// The flag belongs to one detail call, never a provider or work cache.
type observationKey struct{}

func Observe(ctx context.Context) context.Context {
	return context.WithValue(ctx, observationKey{}, new(atomic.Bool))
}

func Partial(ctx context.Context) bool {
	flag, _ := ctx.Value(observationKey{}).(*atomic.Bool)
	return flag != nil && flag.Load()
}

// MarkPartial is used by native providers before skipping a missing ID or
// manufacturing a line number. It has no effect outside an observed request.
func MarkPartial(ctx context.Context) {
	if flag, ok := ctx.Value(observationKey{}).(*atomic.Bool); ok {
		flag.Store(true)
	}
}

// CheckSource runs before adapters drop malformed entries, fill absent IDs or
// discard pagination metadata. A valid numeric ID retains its original digits.
func CheckSource(ctx context.Context, raw []byte, video bool, item string) {
	flag, _ := ctx.Value(observationKey{}).(*atomic.Bool)
	if flag == nil {
		return
	}
	type unit struct {
		ID any `json:"id"`
	}
	var source struct {
		Completeness
		ID       any    `json:"id"`
		Chapters []unit `json:"chapters"`
		Lines    []struct {
			Completeness
			ID       any    `json:"id"`
			Episodes []unit `json:"episodes"`
		} `json:"lines"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if dec.Decode(&source) != nil {
		flag.Store(true)
		return
	}
	id := func(value any) string {
		switch v := value.(type) {
		case string:
			return v
		case json.Number:
			return v.String()
		}
		return ""
	}
	if source.ID != nil && id(source.ID) != item {
		flag.Store(true)
	}
	check := func(units []unit) {
		if units == nil || !source.Allows(len(units)) {
			flag.Store(true)
		}
		for _, row := range units {
			if strings.TrimSpace(id(row.ID)) == "" {
				flag.Store(true)
			}
		}
	}
	if !video {
		check(source.Chapters)
		return
	}
	if source.Lines == nil || (len(source.Lines) == 0 && !source.Allows(0)) {
		flag.Store(true)
	}
	for _, line := range source.Lines {
		if strings.TrimSpace(id(line.ID)) == "" || len(line.Episodes) == 0 || !line.Allows(len(line.Episodes)) {
			flag.Store(true)
		}
		check(line.Episodes)
	}
}
