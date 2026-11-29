package datetimetool

import (
	"fmt"
	"time"
	_ "time/tzdata"

	"github.com/verikod/hector/pkg/tool"
	"github.com/verikod/hector/pkg/tool/functiontool"
)

// Args asks for the current time. An empty timezone uses the browser
// timezone sent with the user's message.
type Args struct {
	Timezone string `json:"timezone,omitempty" jsonschema:"IANA timezone, such as Europe/Istanbul. Leave empty to use the user's browser timezone."`
}

// New creates the built-in datetime tool.
func New() (tool.CallableTool, error) {
	return functiontool.New(
		functiontool.Config{
			Name:        "datetime",
			Description: "Current date and time. Use this for today, tomorrow, and any date counted from now. Leave timezone empty to use the user's browser timezone. Name another IANA timezone only when the user asks about a different place.",
		},
		func(ctx tool.Context, args Args) (map[string]any, error) {
			zone, source := resolveZone(args.Timezone, browserZone(ctx))
			loc, err := time.LoadLocation(zone)
			if err != nil {
				return nil, fmt.Errorf("unknown timezone %q", zone)
			}
			now := time.Now().In(loc)
			return map[string]any{
				"timezone":  zone,
				"source":    source,
				"datetime":  now.Format(time.RFC3339),
				"date":      now.Format("2006-01-02"),
				"time":      now.Format("15:04"),
				"weekday":   now.Weekday().String(),
				"utcOffset": now.Format("-07:00"),
			}, nil
		},
	)
}

func resolveZone(requested, fromBrowser string) (string, string) {
	if requested != "" {
		return requested, "requested"
	}
	if fromBrowser != "" {
		return fromBrowser, "browser"
	}
	return "UTC", "utc"
}

func browserZone(ctx tool.Context) string {
	if ctx == nil || ctx.UserContent() == nil {
		return ""
	}
	return metadataString(ctx.UserContent().Metadata, "browser_timezone")
}

func metadataString(metadata map[string]any, key string) string {
	if metadata == nil {
		return ""
	}
	value, ok := metadata[key].(string)
	if !ok {
		return ""
	}
	return value
}
