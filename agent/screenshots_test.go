package agent

import (
	"reflect"
	"testing"
)

func TestScreenshotPaths(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want []string
	}{
		{"playwright mcp link", "### Result\n- [Screenshot of viewport](/data/work/browser/page-2026-12-18T10-00-00-000Z.png)\n### Ran Playwright code", []string{"/data/work/browser/page-2026-12-18T10-00-00-000Z.png"}},
		{"relative link", "- [Screenshot of full page](./page-1.jpeg)", []string{"./page-1.jpeg"}},
		{"bare path", "Screenshot saved to /tmp/shots/login.webp", []string{"/tmp/shots/login.webp"}},
		{"dedupe and order", "/a/1.png and /a/2.png then /a/1.png", []string{"/a/1.png", "/a/2.png"}},
		{"urls are skipped", "GET https://example.com/logo.png 200", nil},
		{"non image", "- [Console](/data/work/browser/console.log)", nil},
		{"no paths", "plain text result", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := screenshotPaths(c.in); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("screenshotPaths(%q) = %#v, want %#v", c.in, got, c.want)
			}
		})
	}
}

func TestScreenshotMetadata(t *testing.T) {
	if m := screenshotMetadata("nothing here"); m != nil {
		t.Fatalf("expected nil metadata, got %s", m)
	}
	m := screenshotMetadata("- [Screenshot of viewport](/w/browser/p.png)")
	if string(m) != `{"screenshots":["/w/browser/p.png"]}` {
		t.Fatalf("unexpected metadata %s", m)
	}
}
