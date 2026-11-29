package waittool

import (
	"fmt"
	"time"

	"github.com/verikod/hector/pkg/tool"
	"github.com/verikod/hector/pkg/tool/functiontool"
)

const maxWait = 30

// Args is the wait request.
type Args struct {
	Seconds int `json:"seconds" jsonschema:"required,description=How many seconds to wait before the next step. The maximum is 30."`
}

// New creates the built-in wait tool. It pauses the turn so the agent can
// check a still-running search without asking the user to wait.
func New() (tool.CallableTool, error) {
	return functiontool.NewWithValidation(
		functiontool.Config{
			Name:        "wait",
			Description: "Wait before the next step. Wait before continuing. Use this when you need to pause and retry a slow or in-progress operation. seconds is at most 30.",
		},
		func(ctx tool.Context, args Args) (map[string]any, error) {
			seconds := bounded(args.Seconds)
			timer := time.NewTimer(time.Duration(seconds) * time.Second)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-timer.C:
				return map[string]any{"waitedSeconds": seconds}, nil
			}
		},
		func(args Args) error {
			if args.Seconds < 1 {
				return fmt.Errorf("seconds must be at least 1")
			}
			return nil
		},
	)
}

func bounded(seconds int) int {
	if seconds < 1 {
		return 1
	}
	if seconds > maxWait {
		return maxWait
	}
	return seconds
}
