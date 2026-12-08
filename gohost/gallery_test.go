package gohost

import (
	"context"
	"path/filepath"
	"testing"
)

// A comic without chapters — a gallery, two of the three 1.17.0 photo sources —
// declares `chapters: null`, and the official client then reads it through
// loadEp with a null episode id. The host must hand null, not "", because
// sources branch on it.
const gallerySource = `
class Gallery extends ComicSource {
  name = 'Gallery'; key = 'gallery'; version = '1'
  search = {load: async () => ({comics: [], maxPage: 1})}
  comic = {
    loadInfo: async (id) => ({title: id, cover: 'c', tags: {}, chapters: null}),
    loadEp: async (id, ep) => ({images: ['ep:' + (ep === null ? 'null' : String(ep))]}),
  }
}`

func TestGalleryChapterIsANullEpisode(t *testing.T) {
	c, err := Open(Options{DataDir: filepath.Join(t.TempDir(), "d"), AppVersion: "1.17.0", Locale: "zh_CN"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	ctx := context.Background()
	if _, err := c.Install(ctx, gallerySource, "file", ""); err != nil {
		t.Fatal(err)
	}
	d, err := c.Details(ctx, "gallery", "album")
	if err != nil {
		t.Fatalf("details: %v", err)
	}
	if len(d.Chapters) != 0 {
		t.Fatalf("chapters = %+v, want none", d.Chapters)
	}
	images, err := c.ChapterImages(ctx, "gallery", "album", "")
	if err != nil {
		t.Fatalf("chapter: %v", err)
	}
	if len(images) != 1 || images[0] != "ep:null" {
		t.Fatalf("images = %v, want the source to see a null episode id", images)
	}
}
