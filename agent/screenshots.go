package agent

import (
	"encoding/json"
	"regexp"
	"strings"
)

// screenshotRef matches an image file path in a tool result. It covers the
// Playwright MCP's markdown link ("- [Screenshot of viewport](/work/browser/page-….png)")
// and a bare path printed by CLI tools ("saved to /work/shot.png"). Only absolute
// or ./-relative paths with an image extension are taken; URLs are skipped.
var screenshotRef = regexp.MustCompile(`(?i)(?:\]\(|^|[\s"'=:(])((?:/|\./|[A-Za-z]:\\)[^\s"'()<>\[\]]+?\.(?:png|jpe?g|webp))(?:\)|$|[\s"',;)])`)

// maxScreenshotsPerResult caps how many paths one tool result can attach.
const maxScreenshotsPerResult = 8

// screenshotPaths returns the distinct image file paths referenced in a tool
// result, in order of appearance.
func screenshotPaths(text string) []string {
	if text == "" || !strings.ContainsAny(text, "./\\") {
		return nil
	}
	var out []string
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		for _, m := range screenshotRef.FindAllStringSubmatch(line, -1) {
			p := m[1]
			if strings.HasPrefix(p, "//") || seen[p] { // protocol-relative URL, or already taken
				continue
			}
			seen[p] = true
			out = append(out, p)
			if len(out) >= maxScreenshotsPerResult {
				return out
			}
		}
	}
	return out
}

// screenshotMetadata is the activity metadata attached to a tool_result that
// produced images, so list payloads (which omit the detail blob) can show them.
func screenshotMetadata(text string) json.RawMessage {
	paths := screenshotPaths(text)
	if len(paths) == 0 {
		return nil
	}
	b, err := json.Marshal(map[string][]string{"screenshots": paths})
	if err != nil {
		return nil
	}
	return b
}
