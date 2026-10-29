// Package plugin is the single entry point clients use to manage sources:
// comic sources, JavaScript video plugins, Kazumi rules and built-in video
// providers share one key namespace and one install/enable/remove flow.
//
// The registry keeps metadata and script text in memory; persistence is the
// client's job (it stores Record values and calls Restore at start-up).
// Nothing a plugin contains runs before Install or Restore is called for it.
package plugin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"sync"

	"github.com/laincat/veneracat-core/comic/js"
	"github.com/laincat/veneracat-core/host"
	"github.com/laincat/veneracat-core/video"
	"github.com/laincat/veneracat-core/video/builtin/hongguo"
	"github.com/laincat/veneracat-core/video/kazumi"
)

// Type of a plugin.
type Type string

const (
	TypeComic   Type = "comic"       // legacy ComicSource script
	TypeVideoJS Type = "video-js"    // VideoSource script
	TypeKazumi  Type = "kazumi-rule" // Kazumi rule JSON
	TypeBuiltin Type = "builtin"     // provider compiled into Core
)

// Record is what the client persists for an installed plugin.
type Record struct {
	Type    Type   `json:"type"`
	Key     string `json:"key"`
	Name    string `json:"name"`
	Version string `json:"version"`
	// Body is the script or rule text; empty for built-ins.
	Body string `json:"body,omitempty"`
	// SHA256 of Body, lower-case hex.
	SHA256 string `json:"sha256,omitempty"`
	// Origin is where Body came from (subscription entry URL, file, backup).
	Origin string `json:"origin,omitempty"`
	// IndexURL is the subscription index the plugin was installed from.
	IndexURL string `json:"indexUrl,omitempty"`
	Enabled  bool   `json:"enabled"`
}

// Builtin describes a provider compiled into Core.
type Builtin struct {
	Key, Name, Version string
	New                func(host.Transport) video.Provider
}

// Builtins lists the built-in providers. They are installed only when the
// user enables them.
var Builtins = []Builtin{
	{Key: "builtin_hongguo", Name: "红果短剧", Version: "0.1.0",
		New: func(t host.Transport) video.Provider { return hongguo.New(t) }},
}

// Errors.
var (
	ErrExists   = errors.New("plugin: key already installed")
	ErrNotFound = errors.New("plugin: not installed")
	ErrDisabled = errors.New("plugin: disabled")
	ErrWrongUse = errors.New("plugin: not this kind of plugin")
	ErrChecksum = errors.New("plugin: content does not match its sha256")
)

// Registry owns the installed plugins of one profile.
type Registry struct {
	js        *js.Runtime
	transport host.Transport

	mu      sync.Mutex
	records map[string]*Record
	video   map[string]video.Provider
}

// New creates a registry. rt runs comic and JavaScript video plugins; t is
// the transport for Kazumi rules and built-ins (wrap it with
// challenge.NewTransport for Cloudflare handling).
func New(rt *js.Runtime, t host.Transport) *Registry {
	return &Registry{js: rt, transport: t, records: map[string]*Record{}, video: map[string]video.Provider{}}
}

// Install validates and activates a plugin. wantSHA256, when not empty,
// must match body. A key already in use is ErrExists; use Replace to update.
func (r *Registry) Install(ctx context.Context, typ Type, body, origin, indexURL, wantSHA256 string) (*Record, error) {
	return r.install(ctx, typ, body, origin, indexURL, wantSHA256, "")
}

// Replace installs a new version over an existing plugin with the same key.
// The old version stays active if the new one fails to load.
func (r *Registry) Replace(ctx context.Context, key string, typ Type, body, origin, indexURL, wantSHA256 string) (*Record, error) {
	r.mu.Lock()
	_, ok := r.records[key]
	r.mu.Unlock()
	if !ok {
		return nil, ErrNotFound
	}
	return r.install(ctx, typ, body, origin, indexURL, wantSHA256, key)
}

func digest(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func (r *Registry) install(ctx context.Context, typ Type, body, origin, indexURL, want, replace string) (*Record, error) {
	sum := digest(body)
	if want != "" && want != sum {
		return nil, ErrChecksum
	}
	rec := &Record{Type: typ, Body: body, SHA256: sum, Origin: origin, IndexURL: indexURL, Enabled: true}
	switch typ {
	case TypeKazumi:
		rule, err := kazumi.Parse([]byte(body))
		if err != nil {
			return nil, err
		}
		p := kazumi.New(rule, r.transport)
		info := p.Info()
		rec.Key, rec.Name, rec.Version = info.Key, info.Name, info.Version
		if err := r.claim(rec.Key, replace); err != nil {
			return nil, err
		}
		r.mu.Lock()
		r.records[rec.Key], r.video[rec.Key] = rec, p
		r.mu.Unlock()
		return clone(rec), nil
	case TypeComic, TypeVideoJS:
		if r.js == nil {
			return nil, errors.New("plugin: no JavaScript runtime")
		}
		// Check the key before running anything, so a duplicate never
		// executes; replacing unloads the old script only after the new one
		// parsed its class line.
		if _, err := js.ClassName(body); err != nil {
			return nil, err
		}
		if replace != "" {
			r.js.Unload(ctx, replace)
		}
		meta, err := r.js.LoadSource(ctx, body)
		if err != nil {
			if replace != "" {
				// Bring the previous version back.
				r.mu.Lock()
				old := r.records[replace]
				r.mu.Unlock()
				if old != nil && old.Enabled {
					_, _ = r.js.LoadSource(ctx, old.Body)
				}
			}
			return nil, err
		}
		gotType := TypeComic
		if meta.Kind == js.KindVideo {
			gotType = TypeVideoJS
		}
		if gotType != typ || (replace != "" && meta.Key != replace) {
			r.js.Unload(ctx, meta.Key)
			if replace != "" {
				r.mu.Lock()
				old := r.records[replace]
				r.mu.Unlock()
				if old != nil && old.Enabled {
					_, _ = r.js.LoadSource(ctx, old.Body)
				}
			}
			if gotType != typ {
				return nil, fmt.Errorf("%w: script is a %s plugin, not %s", ErrWrongUse, gotType, typ)
			}
			return nil, fmt.Errorf("plugin: update for %s declares key %s", replace, meta.Key)
		}
		rec.Key, rec.Name, rec.Version = meta.Key, meta.Name, meta.Version
		if err := r.claim(rec.Key, replace); err != nil {
			r.js.Unload(ctx, meta.Key)
			return nil, err
		}
		r.mu.Lock()
		r.records[rec.Key] = rec
		if gotType == TypeVideoJS {
			vp, _ := r.js.VideoProvider(rec.Key)
			r.video[rec.Key] = vp
		}
		r.mu.Unlock()
		return clone(rec), nil
	}
	return nil, fmt.Errorf("plugin: unknown type %q", typ)
}

// claim reserves key unless it belongs to another installed plugin.
func (r *Registry) claim(key, replace string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.records[key]; ok && key != replace {
		return fmt.Errorf("%w: %s", ErrExists, key)
	}
	return nil
}

// EnableBuiltin installs a built-in provider.
func (r *Registry) EnableBuiltin(key string) (*Record, error) {
	for _, b := range Builtins {
		if b.Key != key {
			continue
		}
		if err := r.claim(key, ""); err != nil {
			return nil, err
		}
		rec := &Record{Type: TypeBuiltin, Key: b.Key, Name: b.Name, Version: b.Version, Origin: "builtin", Enabled: true}
		r.mu.Lock()
		r.records[key], r.video[key] = rec, b.New(r.transport)
		r.mu.Unlock()
		return clone(rec), nil
	}
	return nil, fmt.Errorf("plugin: no built-in %q", key)
}

// Restore re-activates persisted records at start-up. Records that fail to
// load are returned with their error and stay in the registry, disabled, so
// the user can see and remove them; they are never silently dropped.
func (r *Registry) Restore(ctx context.Context, recs []Record) map[string]error {
	failed := map[string]error{}
	for _, rec := range recs {
		rec := rec
		var err error
		switch {
		case rec.Type == TypeBuiltin:
			_, err = r.EnableBuiltin(rec.Key)
		case rec.SHA256 != "" && digest(rec.Body) != rec.SHA256:
			err = ErrChecksum
		default:
			_, err = r.Install(ctx, rec.Type, rec.Body, rec.Origin, rec.IndexURL, "")
		}
		if err == nil && !rec.Enabled {
			if derr := r.SetEnabled(ctx, rec.Key, false); derr != nil {
				failed[rec.Key] = derr
			}
			continue
		}
		if err != nil {
			failed[rec.Key] = err
			bad := rec
			bad.Enabled = false
			r.mu.Lock()
			if _, exists := r.records[rec.Key]; !exists {
				r.records[rec.Key] = &bad
			}
			r.mu.Unlock()
		}
	}
	return failed
}

// SetEnabled turns a plugin on or off without removing it. A disabled
// script is unloaded from the engine; enabling loads it again.
func (r *Registry) SetEnabled(ctx context.Context, key string, on bool) error {
	r.mu.Lock()
	rec, ok := r.records[key]
	r.mu.Unlock()
	if !ok {
		return ErrNotFound
	}
	if rec.Enabled == on {
		return nil
	}
	switch rec.Type {
	case TypeComic, TypeVideoJS:
		if on {
			if _, err := r.js.LoadSource(ctx, rec.Body); err != nil {
				return err
			}
			if rec.Type == TypeVideoJS {
				vp, _ := r.js.VideoProvider(key)
				r.mu.Lock()
				r.video[key] = vp
				r.mu.Unlock()
			}
		} else {
			r.js.Unload(ctx, key)
		}
	case TypeKazumi:
		if on {
			rule, err := kazumi.Parse([]byte(rec.Body))
			if err != nil {
				return err
			}
			r.mu.Lock()
			r.video[key] = kazumi.New(rule, r.transport)
			r.mu.Unlock()
		}
	case TypeBuiltin:
		if on {
			for _, b := range Builtins {
				if b.Key == key {
					r.mu.Lock()
					r.video[key] = b.New(r.transport)
					r.mu.Unlock()
				}
			}
		}
	}
	r.mu.Lock()
	rec.Enabled = on
	if !on {
		delete(r.video, key)
	}
	r.mu.Unlock()
	return nil
}

// Remove uninstalls a plugin.
func (r *Registry) Remove(ctx context.Context, key string) error {
	r.mu.Lock()
	rec, ok := r.records[key]
	r.mu.Unlock()
	if !ok {
		return ErrNotFound
	}
	if (rec.Type == TypeComic || rec.Type == TypeVideoJS) && rec.Enabled {
		r.js.Unload(ctx, key)
	}
	r.mu.Lock()
	delete(r.records, key)
	delete(r.video, key)
	r.mu.Unlock()
	return nil
}

// List returns installed plugins sorted by key.
func (r *Registry) List() []Record {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Record, 0, len(r.records))
	for _, rec := range r.records {
		out = append(out, *rec)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// Get returns one record.
func (r *Registry) Get(key string) (Record, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[key]
	if !ok {
		return Record{}, false
	}
	return *rec, true
}

// Video returns the provider of an enabled video plugin.
func (r *Registry) Video(key string) (video.Provider, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[key]
	switch {
	case !ok:
		return nil, ErrNotFound
	case rec.Type == TypeComic:
		return nil, ErrWrongUse
	case !rec.Enabled:
		return nil, ErrDisabled
	}
	p, ok := r.video[key]
	if !ok {
		return nil, ErrDisabled
	}
	return p, nil
}

// Comic checks that key is an enabled comic source and returns the runtime
// to call it with.
func (r *Registry) Comic(key string) (*js.Runtime, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	rec, ok := r.records[key]
	switch {
	case !ok:
		return nil, ErrNotFound
	case rec.Type != TypeComic:
		return nil, ErrWrongUse
	case !rec.Enabled:
		return nil, ErrDisabled
	}
	return r.js, nil
}

func clone(r *Record) *Record { c := *r; return &c }
