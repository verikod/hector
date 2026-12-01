package mcptoolset

import (
	"regexp"
	"sort"
	"strings"

	"github.com/verikod/hector/pkg/agent"
)

var metadataPlaceholder = regexp.MustCompile(`\{metadata:([A-Za-z0-9_:-]+)\}`)

func (t *Toolset) resolve(ctx agent.ReadonlyContext) (string, map[string]string, bool) {
	meta := messageMetadata(ctx)
	url, ok := resolveValue(t.cfg.URL, meta)
	if !ok || url == "" {
		return "", nil, false
	}
	headers := make(map[string]string, len(t.cfg.Headers))
	for key, value := range t.cfg.Headers {
		resolved, ok := resolveValue(value, meta)
		if !ok {
			return "", nil, false
		}
		headers[key] = resolved
	}
	return url, headers, true
}

func messageMetadata(ctx agent.ReadonlyContext) map[string]string {
	if ctx == nil || ctx.UserContent() == nil {
		return nil
	}
	out := make(map[string]string)
	for key, value := range ctx.UserContent().Metadata {
		text, ok := value.(string)
		if ok && text != "" {
			out[key] = text
		}
	}
	return out
}

func resolveValue(value string, meta map[string]string) (string, bool) {
	missing := false
	resolved := metadataPlaceholder.ReplaceAllStringFunc(value, func(match string) string {
		parts := metadataPlaceholder.FindStringSubmatch(match)
		if len(parts) != 2 {
			missing = true
			return ""
		}
		replacement, ok := meta[parts[1]]
		if !ok || replacement == "" {
			missing = true
			return ""
		}
		return replacement
	})
	if missing {
		return "", false
	}
	return resolved, true
}

// sessionKey produces a cache key for an HTTP session. All resolved headers are
// included so that two callers with the same URL but different per-user headers
// (e.g. tenant routing via X-Tenant-ID) are never merged into the same session.
func sessionKey(url string, headers map[string]string) string {
	keys := make([]string, 0, len(headers))
	for k := range headers {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var sb strings.Builder
	sb.WriteString(url)
	for _, k := range keys {
		sb.WriteByte('\n')
		sb.WriteString(k)
		sb.WriteByte('=')
		sb.WriteString(headers[k])
	}
	return sb.String()
}
