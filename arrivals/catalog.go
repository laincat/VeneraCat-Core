package arrivals

import (
	"encoding/json"
	"maps"
	"strings"
)

// Complete detail calls have no cursor. Reject positive or malformed paging
// hints even when the UI can still draw the available portion of the result.
type Completeness struct {
	Partial       json.RawMessage `json:"partial"`
	Complete      json.RawMessage `json:"complete"`
	HasMore       json.RawMessage `json:"hasMore"`
	Next          json.RawMessage `json:"next"`
	MaxPage       json.RawMessage `json:"maxPage"`
	TotalPages    json.RawMessage `json:"totalPages"`
	Total         json.RawMessage `json:"total"`
	TotalChapters json.RawMessage `json:"totalChapters"`
	TotalEpisodes json.RawMessage `json:"totalEpisodes"`
}

func (h Completeness) Allows(n int) bool {
	if n < 0 || (h.Partial != nil && string(h.Partial) != "false") ||
		(h.Complete != nil && string(h.Complete) != "true") || (h.HasMore != nil && string(h.HasMore) != "false") ||
		(h.Next != nil && string(h.Next) != `""` && string(h.Next) != "null") {
		return false
	}
	merged := string(h.Complete) == "true"
	for _, raw := range []json.RawMessage{h.Total, h.TotalChapters, h.TotalEpisodes} {
		if raw == nil {
			continue
		}
		var count *int
		if json.Unmarshal(raw, &count) != nil || count == nil || *count != n {
			return false
		}
		merged = true
	}
	for _, raw := range []json.RawMessage{h.MaxPage, h.TotalPages} {
		if raw == nil {
			continue
		}
		var pages *int
		if json.Unmarshal(raw, &pages) != nil || pages == nil || *pages < 0 || (*pages > 1 && !merged) {
			return false
		}
	}
	return true
}

func stable(id string) bool {
	if id == "" || strings.TrimSpace(id) != id || strings.ContainsRune(id, '\x00') {
		return false
	}
	// Some routes use signed playback URLs as IDs. A rotating query is not
	// evidence of a newly released episode.
	return !strings.ContainsAny(id, "?#")
}

type ids map[string]bool

func (set ids) add(id string) bool {
	key := digest(id)
	if !stable(id) || set[key] {
		return false
	}
	set[key] = true
	return true
}

// ComicSource accepts {id:title} and {group:{id:title}}. Decode the
// object stream so a duplicate key cannot be silently overwritten by a map.
func comicIDs(dec *json.Decoder, set ids, grouped bool) bool {
	if tok, _ := dec.Token(); tok != json.Delim('{') {
		return false
	}
	keys := map[string]bool{}
	for dec.More() {
		key, _ := dec.Token()
		id, ok := key.(string)
		if !ok || keys[id] {
			return false
		}
		keys[id] = true
		var value json.RawMessage
		if dec.Decode(&value) != nil {
			return false
		}
		switch value[0] {
		case '{':
			if grouped || !comicIDs(json.NewDecoder(strings.NewReader(string(value))), set, true) {
				return false
			}
		case '"':
			if !set.add(id) {
				return false
			}
		default:
			return false
		}
	}
	tok, _ := dec.Token()
	return len(keys) > 0 && tok == json.Delim('}')
}

func catalog(kind, item, raw string) ids {
	type unit struct {
		ID string `json:"id"`
	}
	var d struct {
		Completeness
		ID       json.RawMessage `json:"id"`
		Title    string          `json:"title"`
		Chapters json.RawMessage `json:"chapters"`
		Lines    []struct {
			Completeness
			ID       string `json:"id"`
			Episodes []unit `json:"episodes"`
		} `json:"lines"`
	}
	if json.Unmarshal([]byte(raw), &d) != nil || strings.TrimSpace(d.Title) == "" {
		return nil
	}
	if d.ID != nil || kind != "comic" {
		var id string
		if json.Unmarshal(d.ID, &id) != nil {
			var num json.Number
			if json.Unmarshal(d.ID, &num) != nil {
				return nil
			}
			id = num.String()
		}
		if id != item {
			return nil
		}
	}
	set := ids{}
	switch kind {
	case "comic":
		if !comicIDs(json.NewDecoder(strings.NewReader(string(d.Chapters))), set, false) {
			return nil
		}
	case "novel":
		var rows []unit
		if json.Unmarshal(d.Chapters, &rows) != nil {
			return nil
		}
		for _, row := range rows {
			if !set.add(row.ID) {
				return nil
			}
		}
	case "video":
		// Mirrors with different IDs cannot be aligned by label or index.
		lines := ids{}
		for i, line := range d.Lines {
			if !lines.add(line.ID) || len(line.Episodes) == 0 || !line.Allows(len(line.Episodes)) {
				return nil
			}
			mirror := ids{}
			for _, row := range line.Episodes {
				if !mirror.add(row.ID) {
					return nil
				}
			}
			if i > 0 && !maps.Equal(set, mirror) {
				return nil
			}
			set = mirror
		}
	}
	if !d.Allows(len(set)) {
		return nil
	}
	return set
}
