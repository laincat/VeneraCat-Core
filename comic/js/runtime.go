// Package js runs legacy ComicSource scripts on MoeJS.
//
// One Runtime owns one JavaScript engine. MoeJS runtimes are used by a
// single goroutine at a time, so the engine lives on an event loop started
// with eventloop.Start, and every access from other goroutines is posted to
// that loop. Host functions that wait (delay, http) return promises the loop
// settles later; synchronous host functions answer directly.
package js

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/eventloop"
	"github.com/laincat/veneracat-core/challenge"
	"github.com/laincat/veneracat-core/comic/html"
	"github.com/laincat/veneracat-core/comic/image"
	"github.com/laincat/veneracat-core/host"
)

//go:embed init.js
var defaultInit string

//go:embed video-prelude.js
var videoPrelude string

// ErrClosed is returned after Close.
var ErrClosed = errors.New("js: runtime closed")

// Runtime is a ComicSource engine.
type Runtime struct {
	opts Options
	svc  Services
	rt   *moejs.Runtime
	loop *eventloop.Loop

	// ctx ends at Close and cancels in-flight host work.
	ctx    context.Context
	cancel context.CancelFunc
	// transport is svc.Transport, wrapped for Cloudflare when a verifier is set.
	transport host.Transport
	// activeKey is the source whose call is running. It is read and written
	// on the loop only.
	activeKey string
	// sources records loaded source keys. smu guards it; it is separate
	// from mu because host functions read it while an Eval holds mu.
	smu     sync.Mutex
	sources map[string]Meta

	mu     sync.Mutex // serialises Eval and guards closed
	closed bool
}

// New creates a runtime, installs the host bridge and runs init.js.
func New(opts Options, svc Services) (*Runtime, error) {
	opts = opts.withDefaults()
	if svc.HTML == nil {
		svc.HTML = html.NewStore()
	}
	if svc.Image == nil {
		svc.Image = image.NewStore(image.Limits{})
	}
	if svc.Log == nil {
		svc.Log = func(string, string, string) {}
	}
	r := &Runtime{opts: opts, svc: svc, sources: map[string]Meta{}}
	r.ctx, r.cancel = context.WithCancel(context.Background())
	// Challenge handling is always on: without a verifier the wrapper still
	// recognises Cloudflare pages and reports them as ErrChallengeRequired,
	// which scripts see as "CloudflareException: <url>".
	r.transport = svc.Transport
	if svc.Transport != nil {
		r.transport = challenge.NewTransport(svc.Transport, svc.Verifier)
	}
	r.rt = moejs.NewRuntime(moejs.Options{MemoryLimit: opts.MemoryLimit})
	loop, err := eventloop.New(r.rt, eventloop.Options{
		// A script error in a timer callback must not stop the loop.
		OnError: func(err error) { r.svc.Log("error", "JS", err.Error()) },
	})
	if err != nil {
		return nil, err
	}
	r.loop = loop
	if err := r.rt.SetGlobal("sendMessage", moejs.NativeFunc(r.sendMessage)); err != nil {
		return nil, err
	}
	if err := r.rt.SetGlobal("appVersion", svc.Env.AppVersion); err != nil {
		return nil, err
	}
	init, err := moejs.CompileScript("<init>", opts.InitScript)
	if err != nil {
		return nil, fmt.Errorf("js: init script: %w", err)
	}
	if _, err := r.rt.RunScript(init); err != nil {
		return nil, fmt.Errorf("js: init script: %w", err)
	}
	// The VideoSource prelude builds on init.js globals. Custom init scripts
	// (tests) that do not define them skip it.
	if opts.InitScript == defaultInit {
		vp, err := moejs.CompileScript("<video-prelude>", videoPrelude)
		if err != nil {
			return nil, fmt.Errorf("js: video prelude: %w", err)
		}
		if _, err := r.rt.RunScript(vp); err != nil {
			return nil, fmt.Errorf("js: video prelude: %w", err)
		}
	}
	if err := loop.Start(); err != nil {
		return nil, err
	}
	return r, nil
}

// Eval runs src and returns its completion value as JSON. A Promise result
// is awaited. ctx cancellation and Options.CallTimeout interrupt the script.
func (r *Runtime) Eval(ctx context.Context, src string) (json.RawMessage, error) {
	script, err := moejs.CompileScript("<eval>", src)
	if err != nil {
		return nil, err
	}
	return r.run(ctx, func(rt *moejs.Runtime) (moejs.Value, error) { return rt.RunScript(script) })
}

type outcome struct {
	val json.RawMessage
	err error
}

// run executes fn on the loop, awaits a promise result and converts it.
func (r *Runtime) run(ctx context.Context, fn func(*moejs.Runtime) (moejs.Value, error)) (json.RawMessage, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, ErrClosed
	}
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, r.opts.CallTimeout)
		defer cancel()
	}
	done := make(chan outcome, 1)
	finish := func(v json.RawMessage, err error) {
		select {
		case done <- outcome{v, err}:
		default:
		}
	}
	posted := r.loop.RunOnLoop(func(rt *moejs.Runtime) {
		rt.ClearInterrupt()
		rt.ResetAllocation()
		v, err := fn(rt)
		if err != nil {
			finish(nil, err)
			return
		}
		r.settle(rt, v, finish)
	})
	if !posted {
		return nil, ErrClosed
	}
	select {
	case o := <-done:
		if isInterrupt(o.err) {
			// Memory limits and other interrupts stop the loop too.
			if err := r.restart(); err != nil {
				return nil, err
			}
		}
		return o.val, o.err
	case <-ctx.Done():
		cause := context.Cause(ctx)
		r.loop.Interrupt(cause)
		if err := r.restart(); err != nil {
			return nil, err
		}
		return nil, cause
	}
}

// restart waits for a stopped or stopping loop to end, clears the pending
// interrupt and starts it again. An interrupt always ends a MoeJS event
// loop; queued timers and tasks survive the restart.
func (r *Runtime) restart() error {
	_ = r.loop.Stop()
	r.rt.ClearInterrupt()
	if err := r.loop.Start(); err != nil {
		r.closed = true
		return fmt.Errorf("js: engine could not restart after interrupt: %w", err)
	}
	return nil
}

func isInterrupt(err error) bool {
	var ie *moejs.InterruptedError
	return errors.As(err, &ie)
}

// settle converts v, awaiting it first when it is a promise.
func (r *Runtime) settle(rt *moejs.Runtime, v moejs.Value, finish func(json.RawMessage, error)) {
	if state, result, ok := moejs.PromiseResult(v); ok {
		switch state {
		case moejs.PromiseFulfilled:
			v = result
		case moejs.PromiseRejected:
			finish(nil, jsError(rt, result))
			return
		default:
			then, err := rt.Get(v, "then")
			if err != nil {
				finish(nil, err)
				return
			}
			onOK := rt.Function("", 1, func(_ *moejs.Realm, _ moejs.Value, a []moejs.Value) (moejs.Value, error) {
				finish(toJSON(rt, moejs.Arg(a, 0)))
				return moejs.Undefined(), nil
			})
			onErr := rt.Function("", 1, func(_ *moejs.Realm, _ moejs.Value, a []moejs.Value) (moejs.Value, error) {
				finish(nil, jsError(rt, moejs.Arg(a, 0)))
				return moejs.Undefined(), nil
			})
			if _, err := rt.CallFunction(then, v, onOK, onErr); err != nil {
				finish(nil, err)
			}
			return
		}
	}
	finish(toJSON(rt, v))
}

func toJSON(rt *moejs.Runtime, v moejs.Value) (json.RawMessage, error) {
	if v.IsUndefined() {
		return json.RawMessage("null"), nil
	}
	out, err := rt.AppendJSON(nil, v)
	if err != nil && strings.Contains(err.Error(), "BigInt") {
		// Standard JSON cannot write BigInt. Results cross to Go as JSON
		// text, so write BigInts as exact integer literals instead.
		out, err = bigIntJSON(rt, v)
	}
	if err != nil {
		return nil, err
	}
	if len(out) == 0 {
		return json.RawMessage("null"), nil
	}
	return out, nil
}

// bigIntJSON serialises v with BigInts written as bare integer literals. It
// marks them with a sentinel during JSON.stringify and strips the quotes.
func bigIntJSON(rt *moejs.Runtime, v moejs.Value) (json.RawMessage, error) {
	fn, err := moejs.CompileScript("<bigint-json>", `(function(v){return JSON.stringify(v,function(k,x){return typeof x==="bigint"?"\u0000vcbig:"+x.toString():x;});})`)
	if err != nil {
		return nil, err
	}
	f, err := rt.RunScript(fn)
	if err != nil {
		return nil, err
	}
	s, err := rt.CallFunction(f, moejs.Undefined(), v)
	if err != nil {
		return nil, err
	}
	text := s.String()
	// JSON.stringify escapes U+0000 as \u0000 inside the string literal.
	quoted := `"\u0000vcbig:`
	var b strings.Builder
	for {
		i := strings.Index(text, quoted)
		if i < 0 {
			b.WriteString(text)
			break
		}
		b.WriteString(text[:i])
		rest := text[i+len(quoted):]
		j := strings.IndexByte(rest, '"')
		if j < 0 {
			return nil, errors.New("js: malformed BigInt serialisation")
		}
		b.WriteString(rest[:j])
		text = rest[j+1:]
	}
	return json.RawMessage(b.String()), nil
}

// ScriptError is a value a script threw or a promise rejected with.
type ScriptError struct {
	Message string
	Stack   string
}

func (e *ScriptError) Error() string { return "js: " + e.Message }

func jsError(rt *moejs.Runtime, v moejs.Value) error {
	msg := v.String()
	if v.IsObject() {
		if m, err := rt.Get(v, "message"); err == nil && !m.IsUndefined() {
			msg = m.String()
		}
	}
	e := &ScriptError{Message: msg}
	if v.IsObject() {
		if s, err := rt.Get(v, "stack"); err == nil && !s.IsUndefined() {
			e.Stack = s.String()
		}
	}
	return e
}

// Close terminates the engine. It is safe to call more than once.
func (r *Runtime) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	r.cancel()
	r.loop.Terminate()
	return nil
}
