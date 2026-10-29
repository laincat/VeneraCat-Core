package js

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/MoeForge/moejs"
	"github.com/laincat/veneracat-core/comic/version"
)

// Kind is the plugin family of a script.
type Kind string

const (
	// KindComic is a legacy ComicSource script (official API).
	KindComic Kind = "comic"
	// KindVideo is a VeneraCat VideoSource script.
	KindVideo Kind = "video"
)

func (k Kind) base() string {
	if k == KindVideo {
		return "VideoSource"
	}
	return "ComicSource"
}

// registry is the JavaScript expression of the kind's source table.
func (k Kind) registry() string { return k.base() + ".sources" }

// Meta describes a loaded source.
type Meta struct {
	Kind    Kind   `json:"kind"`
	Name    string `json:"name"`
	Key     string `json:"key"`
	Version string `json:"version"`
	// MinAppVersion is minAppVersion for comic sources and minCoreVersion
	// for video sources.
	MinAppVersion string `json:"minAppVersion,omitempty"`
	URL           string `json:"url,omitempty"`
}

// LoadError is a source that cannot be installed.
type LoadError struct{ Reason string }

func (e *LoadError) Error() string { return "js: invalid source: " + e.Reason }

var (
	keyPattern   = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
	classPattern = regexp.MustCompile(`^class\s+([A-Za-z_$][A-Za-z0-9_$]*)\s+extends\s+(ComicSource|VideoSource)\b`)
)

// ClassName finds the source class: the first line that starts with
// "class " and contains "extends ComicSource", as the official parser does,
// or "extends VideoSource" for video plugins.
func ClassName(source string) (string, error) {
	name, _, err := classOf(source)
	return name, err
}

func classOf(source string) (string, Kind, error) {
	for _, line := range splitLines(source) {
		t := strings.TrimSpace(line)
		if !strings.HasPrefix(t, "class ") {
			continue
		}
		if !strings.Contains(t, "extends ComicSource") && !strings.Contains(t, "extends VideoSource") {
			return "", "", &LoadError{"the first class must extend ComicSource or VideoSource"}
		}
		m := classPattern.FindStringSubmatch(t)
		if m == nil {
			return "", "", &LoadError{"cannot read the class name"}
		}
		if m[2] == "VideoSource" {
			return m[1], KindVideo, nil
		}
		return m[1], KindComic, nil
	}
	return "", "", &LoadError{"no class extends ComicSource or VideoSource"}
}

// LoadSource evaluates a ComicSource or VideoSource script, validates its
// metadata, registers it under <Base>.sources[key] and runs init(). Nothing
// in the script runs before this call. Comic and video keys share one
// namespace, so a key identifies one plugin.
func (r *Runtime) LoadSource(ctx context.Context, source string) (Meta, error) {
	class, kind, err := classOf(source)
	if err != nil {
		return Meta{}, err
	}
	minField := "minAppVersion"
	if kind == KindVideo {
		minField = "minCoreVersion"
	}
	// The script runs inside a function so its top-level declarations stay
	// private, as with the official loader. The instance is returned and
	// kept in a temporary global until it is validated.
	wrapped := "(function(){\n" + strings.ReplaceAll(source, "\r\n", "\n") +
		"\n;globalThis.__vcPending = new " + class + "();})();" +
		"(function(s){return {name:s.name,key:s.key,version:s.version,minAppVersion:s." + minField + ",url:s.url};})(globalThis.__vcPending)"
	raw, err := r.Eval(ctx, wrapped)
	if err != nil {
		r.dropPending(ctx)
		return Meta{}, fmt.Errorf("js: source failed to evaluate: %w", err)
	}
	var m struct {
		Name, Key, Version, MinAppVersion, URL any
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		r.dropPending(ctx)
		return Meta{}, err
	}
	meta := Meta{Kind: kind, Name: anyText(m.Name), Key: anyText(m.Key), Version: anyText(m.Version),
		MinAppVersion: anyText(m.MinAppVersion), URL: anyText(m.URL)}
	if err := r.validate(meta); err != nil {
		r.dropPending(ctx)
		return Meta{}, err
	}
	reg := "(function(k){" + kind.registry() + "[k]=globalThis.__vcPending;delete globalThis.__vcPending;" +
		"var s=" + kind.registry() + "[k];return typeof s.init==='function';})(" + strconv.Quote(meta.Key) + ")"
	hasInit, err := r.Eval(ctx, reg)
	if err != nil {
		return Meta{}, err
	}
	r.smu.Lock()
	r.sources[meta.Key] = meta
	r.smu.Unlock()
	if string(hasInit) == "true" {
		if _, err := r.Call(ctx, meta.Key, "init"); err != nil {
			r.Unload(ctx, meta.Key)
			return Meta{}, fmt.Errorf("js: %s init failed: %w", meta.Key, err)
		}
	}
	return meta, nil
}

func (r *Runtime) dropPending(ctx context.Context) {
	_, _ = r.Eval(ctx, "delete globalThis.__vcPending; null")
}

func (r *Runtime) validate(m Meta) error {
	switch {
	case m.Name == "":
		return &LoadError{"name is required"}
	case m.Key == "":
		return &LoadError{"key is required"}
	case m.Version == "":
		return &LoadError{"version is required"}
	case !keyPattern.MatchString(m.Key):
		return &LoadError{fmt.Sprintf("key %q is invalid", m.Key)}
	}
	r.smu.Lock()
	_, dup := r.sources[m.Key]
	r.smu.Unlock()
	if dup {
		return &LoadError{fmt.Sprintf("key(%s) already exists", m.Key)}
	}
	if m.MinAppVersion != "" {
		have, field := r.svc.Env.AppVersion, "minAppVersion"
		if m.Kind == KindVideo {
			have, field = CoreVersion, "minCoreVersion"
		}
		have = strings.SplitN(have, "-", 2)[0]
		if version.Newer(m.MinAppVersion, have) {
			return &LoadError{fmt.Sprintf("%s %s is required", field, m.MinAppVersion)}
		}
	}
	return nil
}

// Unload removes a source from the engine.
func (r *Runtime) Unload(ctx context.Context, key string) {
	_, _ = r.Eval(ctx, "delete "+r.registryOf(key)+"["+strconv.Quote(key)+"]; null")
	r.smu.Lock()
	delete(r.sources, key)
	r.smu.Unlock()
}

// Sources lists loaded sources.
func (r *Runtime) Sources() []Meta {
	r.smu.Lock()
	defer r.smu.Unlock()
	out := make([]Meta, 0, len(r.sources))
	for _, m := range r.sources {
		out = append(out, m)
	}
	return out
}

// ErrNoFunction means the source does not define the requested function.
var ErrNoFunction = errors.New("js: source does not define this function")

var pathPattern = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*(\.[A-Za-z_$][A-Za-z0-9_$]*|\[[0-9]+\])*$`)

// Has reports whether <Base>.sources[key].<path> is defined.
func (r *Runtime) Has(ctx context.Context, key, path string) (bool, error) {
	if !pathPattern.MatchString(path) {
		return false, fmt.Errorf("js: invalid path %q", path)
	}
	out, err := r.Eval(ctx, "(function(){try{var v="+r.registryOf(key)+"["+strconv.Quote(key)+"]."+path+
		";return v!==null&&v!==undefined;}catch(e){return false;}})()")
	return string(out) == "true", err
}

// Call invokes <Base>.sources[key].<path>(args...) with `this` bound to
// the object that holds the function, awaits a promise result and returns
// the result as JSON. Arguments are passed as JSON text, so json.Number and
// json.RawMessage keep their exact digits. path is a dotted property path
// such as "search.load" or "explore[0].load".
func (r *Runtime) Call(ctx context.Context, key, path string, args ...any) (json.RawMessage, error) {
	if !pathPattern.MatchString(path) {
		return nil, fmt.Errorf("js: invalid path %q", path)
	}
	argJSON, err := json.Marshal(args)
	if err != nil {
		return nil, fmt.Errorf("js: arguments: %w", err)
	}
	if args == nil {
		argJSON = []byte("[]")
	}
	owner, name := path, ""
	if i := strings.LastIndexAny(path, ".["); i >= 0 {
		owner, name = path[:i], path[i:]
	} else {
		owner, name = "", "."+path
	}
	base := r.registryOf(key) + "[" + strconv.Quote(key) + "]"
	holder := base
	if owner != "" {
		holder = base + "." + owner
	}
	argVal, err := r.parseArgs(argJSON)
	if err != nil {
		return nil, err
	}
	src := "(function(h){if(h===undefined||h===null)throw new Error('" + errNoFn + "');var f=h" + name +
		";if(typeof f!=='function')throw new Error('" + errNoFn + "');return f.apply(h,globalThis.__vcArgs);})(" + holder + ")"
	return r.runAs(ctx, key, func(rt *moejs.Runtime) (moejs.Value, error) {
		v, err := rt.ParseJSON(argVal)
		if err != nil {
			return moejs.Undefined(), err
		}
		if err := rt.SetGlobal("__vcArgs", v); err != nil {
			return moejs.Undefined(), err
		}
		script, err := moejs.CompileScript("<call "+key+"."+path+">", src)
		if err != nil {
			return moejs.Undefined(), err
		}
		return rt.RunScript(script)
	})
}

const errNoFn = "__vc_no_function__"

func (r *Runtime) parseArgs(b []byte) ([]byte, error) {
	if !json.Valid(b) {
		return nil, errors.New("js: arguments are not valid JSON")
	}
	return b, nil
}

// runAs is run with activeKey set to key for the duration of the call, so
// http and cookie messages use that source's partition.
func (r *Runtime) runAs(ctx context.Context, key string, fn func(*moejs.Runtime) (moejs.Value, error)) (json.RawMessage, error) {
	out, err := r.run(ctx, func(rt *moejs.Runtime) (moejs.Value, error) {
		r.activeKey = key
		return fn(rt)
	})
	if err != nil && strings.Contains(err.Error(), errNoFn) {
		return nil, ErrNoFunction
	}
	return out, err
}

func anyText(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	}
	return fmt.Sprint(v)
}

// CoreVersion is the VeneraCat Core API level video plugins compare their
// minCoreVersion against.
const CoreVersion = "1.0.0"

// registryOf returns the JavaScript source table holding key. Unknown keys
// (for example during init(), before registration completes) default to
// the comic table, matching the official behaviour.
func (r *Runtime) registryOf(key string) string {
	r.smu.Lock()
	m, ok := r.sources[key]
	r.smu.Unlock()
	if ok {
		return m.Kind.registry()
	}
	return KindComic.registry()
}
