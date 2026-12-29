package mobile

import (
	"context"
	"encoding/json"
	"strconv"

	"github.com/laincat/veneracat-core/arrivals"
)

// ObserveShelfDetail opts an existing reservation into the optional partial
// field. It starts no call, grants no capability and shares its cancellation.
func (c *Core) ObserveShelfDetail(reservation string) string {
	id, err := strconv.ParseInt(reservation, 10, 64)
	if err != nil {
		return ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	ctx := c.reserved[id]
	if ctx == nil || ctx.Err() != nil {
		return ""
	}
	c.reserved[id] = arrivals.Observe(ctx)
	return "ok"
}

func encodeShelfDetail(ctx context.Context, detail any) (string, error) {
	out, err := encode(detail)
	if err == nil && arrivals.Partial(ctx) && len(out) > 2 && out[0] == '{' {
		out = `{"partial":true,` + out[1:]
	}
	return out, err
}

// ShelfArrivals is a pure, optional one-string selector. Older Apple clients
// can ignore it and newer clients can probe the selector on an older framework.
// An empty reply means unavailable, never a known count of zero.
func (*Core) ShelfArrivals(input string) (reply string) {
	defer func() {
		if recover() != nil {
			reply = ""
		}
	}()
	var req arrivals.Request
	if json.Unmarshal([]byte(input), &req) != nil {
		return ""
	}
	result, err := arrivals.Reduce(req)
	if err != nil {
		return ""
	}
	out, err := json.Marshal(result)
	if err != nil {
		return ""
	}
	return string(out)
}
