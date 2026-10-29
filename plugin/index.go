package plugin

import (
	"context"
	"fmt"

	"github.com/laincat/veneracat-core/subscription"
)

// FromVideoIndex maps a vcvideo.json plugin type to a registry type.
func FromVideoIndex(t string) (Type, error) {
	switch t {
	case subscription.TypeJS:
		return TypeVideoJS, nil
	case subscription.TypeKazumi:
		return TypeKazumi, nil
	}
	return "", fmt.Errorf("plugin: vcvideo type %q is not supported", t)
}

// InstallFromVideoIndex installs an entry of a vcvideo.json index. body is
// the file the client downloaded from entry.URL; the entry's sha256, when
// present, is enforced. The installed key must equal the entry's key, so an
// index cannot install something other than what it lists.
func (r *Registry) InstallFromVideoIndex(ctx context.Context, indexURL string, entry subscription.Plugin, body string) (*Record, error) {
	typ, err := FromVideoIndex(entry.Type)
	if err != nil {
		return nil, err
	}
	rec, err := r.Install(ctx, typ, body, entry.URL, indexURL, entry.SHA256)
	if err != nil {
		return nil, err
	}
	if rec.Key != entry.Key {
		_ = r.Remove(ctx, rec.Key)
		return nil, fmt.Errorf("plugin: index entry %s installed key %s", entry.Key, rec.Key)
	}
	return rec, nil
}

// InstallFromComicIndex installs an entry of a comic index.json. body is the
// downloaded script. The script's key must equal the entry's key.
func (r *Registry) InstallFromComicIndex(ctx context.Context, indexURL string, entry subscription.Entry, body string) (*Record, error) {
	rec, err := r.Install(ctx, TypeComic, body, entry.URL, indexURL, "")
	if err != nil {
		return nil, err
	}
	if rec.Key != entry.Key {
		_ = r.Remove(ctx, rec.Key)
		return nil, fmt.Errorf("plugin: index entry %s installed key %s", entry.Key, rec.Key)
	}
	return rec, nil
}
