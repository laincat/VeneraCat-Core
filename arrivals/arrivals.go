// Package arrivals compares complete detail responses for one shelf membership.
// The host orders observations and owns the opaque checkpoint. No title, cover,
// playback URL or raw chapter ID needs to survive in that checkpoint.
package arrivals

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

// Request addresses a single membership. Scope is a host-provided opaque key
// for a library, source revision and work. Only catalog accepts detail JSON.
type Request struct {
	Scope  string `json:"scope"`
	Kind   string `json:"kind"`
	Item   string `json:"item"`
	State  string `json:"state"`
	Action string `json:"action"` // catalog, read, inspect
	Detail string `json:"detail,omitempty"`
	Unit   string `json:"unit,omitempty"`
}

// Result.Count is nil until a comparable complete catalog is available.
type Result struct {
	State string `json:"state"`
	Count *int   `json:"count"`
	// Pending preserves positive evidence across an incomplete observation.
	// In that case there is no authoritative count, including after the last read.
	Pending bool `json:"pending,omitempty"`
}

type checkpoint struct {
	Scope string          `json:"scope"`
	Seen  map[string]bool `json:"seen"`           // true only for pending new units
	Read  map[string]bool `json:"read,omitempty"` // read ahead of the catalog
	Known bool            `json:"known"`
}

func digest(s string) string {
	sum := sha256.Sum256([]byte(s))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func restore(scope, state string) (*checkpoint, error) {
	if state == "" {
		return &checkpoint{Scope: scope, Seen: make(map[string]bool)}, nil
	}
	var c checkpoint
	checksum, body, ok := strings.Cut(state, ".")
	if !ok || checksum != digest(body) || json.Unmarshal([]byte(body), &c) != nil ||
		c.Scope != scope || c.Seen == nil || (c.Known && len(c.Seen) == 0) {
		return nil, errors.New("arrivals: invalid checkpoint")
	}
	return &c, nil
}

// Reduce never shrinks the trusted set. Losing an ID could mean a truncated
// response, deletion, changed provider namespace or a temporary access limit.
// Keep the old baseline and pending IDs until they can all be compared again.
func Reduce(r Request) (Result, error) {
	if r.Scope == "" || strings.TrimSpace(r.Item) == "" || (r.Kind != "comic" && r.Kind != "novel" && r.Kind != "video") {
		return Result{}, errors.New("arrivals: invalid work")
	}
	keys, _ := json.Marshal([]string{"v1", r.Scope, r.Kind, r.Item})
	c, err := restore(digest(string(keys)), r.State)
	if err != nil {
		return Result{}, err
	}
	switch r.Action {
	case "catalog":
		units := catalog(r.Kind, r.Item, r.Detail)
		c.Known = len(units) > 0
		for id := range c.Seen {
			if !units[id] {
				c.Known = false
				break
			}
		}
		if c.Known {
			baseline := len(c.Seen) == 0
			for id := range units {
				if _, ok := c.Seen[id]; !ok {
					c.Seen[id] = !baseline && !c.Read[id]
					delete(c.Read, id)
				}
			}
		}
	case "read":
		if !stable(r.Unit) {
			return Result{}, errors.New("arrivals: invalid unit")
		}
		id := digest(r.Unit)
		if _, ok := c.Seen[id]; ok {
			c.Seen[id] = false
		} else {
			// Progress can arrive before a refresh finishes or from an archive.
			if c.Read == nil {
				c.Read = make(map[string]bool)
			}
			c.Read[id] = true
		}
	case "inspect":
	default:
		return Result{}, errors.New("arrivals: invalid action")
	}
	body, err := json.Marshal(c)
	if err != nil {
		return Result{}, err
	}
	out := Result{State: digest(string(body)) + "." + string(body)}
	n := 0
	for _, pending := range c.Seen {
		if pending {
			n++
		}
	}
	if c.Known {
		out.Count = &n
	} else {
		out.Pending = n > 0
	}
	return out, nil
}
