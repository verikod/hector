package datetimetool

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/verikod/hector/pkg/tool"
	"github.com/verikod/hector/pkg/tool/functiontool"
)

// Args is one calendar question. An empty timezone uses the browser timezone
// sent with the user's message. An empty date means today in that timezone.
type Args struct {
	Timezone  string `json:"timezone,omitempty" jsonschema:"IANA timezone, such as Europe/Istanbul. Leave empty to use the user's browser timezone."`
	Operation string `json:"operation,omitempty" jsonschema:"now, add, weekday, between, week, or next_weekday. Default now."`
	Date      string `json:"date,omitempty" jsonschema:"Start date YYYY-MM-DD. Empty means today in the timezone."`
	OtherDate string `json:"otherDate,omitempty" jsonschema:"Second date YYYY-MM-DD, used by between."`
	Days      int    `json:"days,omitempty" jsonschema:"Days to add. Negative subtracts."`
	Weeks     int    `json:"weeks,omitempty" jsonschema:"Weeks to add. Negative subtracts."`
	Months    int    `json:"months,omitempty" jsonschema:"Months to add. Negative subtracts."`
	Years     int    `json:"years,omitempty" jsonschema:"Years to add. Negative subtracts."`
	Weekday   string `json:"weekday,omitempty" jsonschema:"Monday through Sunday, used by next_weekday."`
}

// New creates the calendar tool. The handler name stays datetime so existing
// agent configuration keeps working. The model sees the tool as calendar.
func New() (tool.CallableTool, error) {
	return functiontool.NewWithValidation(
		functiontool.Config{
			Name: "calendar",
			Description: "Calendar for the user's timezone. Use it for today, tomorrow, weekdays, weeks, and stay length. " +
				"operation now returns the current date and time. " +
				"operation add moves date by days, weeks, months, or years; negative numbers subtract. An empty date means today. " +
				"operation weekday names the day of date. " +
				"operation between counts the days from date to otherDate, which is the number of nights for a hotel stay. " +
				"operation week returns the Monday and Sunday around date. " +
				"operation next_weekday returns the next named weekday after date. " +
				"Leave timezone empty to use the browser timezone.",
		},
		func(ctx tool.Context, args Args) (map[string]any, error) {
			zone, source := resolveZone(args.Timezone, browserZone(ctx))
			loc, err := time.LoadLocation(zone)
			if err != nil {
				return nil, fmt.Errorf("unknown timezone %q", zone)
			}
			return answer(time.Now().In(loc), loc, zone, source, args)
		},
		func(args Args) error {
			switch operation(args.Operation) {
			case "now", "add", "weekday", "between", "week", "next_weekday":
			default:
				return fmt.Errorf("operation must be now, add, weekday, between, week, or next_weekday")
			}
			if args.Date != "" {
				if _, err := time.Parse("2006-01-02", args.Date); err != nil {
					return fmt.Errorf("date must be YYYY-MM-DD")
				}
			}
			if args.OtherDate != "" {
				if _, err := time.Parse("2006-01-02", args.OtherDate); err != nil {
					return fmt.Errorf("otherDate must be YYYY-MM-DD")
				}
			}
			if operation(args.Operation) == "between" && (args.Date == "" || args.OtherDate == "") {
				return fmt.Errorf("between needs date and otherDate")
			}
			if operation(args.Operation) == "next_weekday" {
				if _, ok := weekdayByName(args.Weekday); !ok {
					return fmt.Errorf("weekday must be Monday through Sunday")
				}
			}
			return nil
		},
	)
}

func answer(now time.Time, loc *time.Location, zone, source string, args Args) (map[string]any, error) {
	start, err := parseDate(args.Date, now, loc)
	if err != nil {
		return nil, err
	}
	result := map[string]any{
		"timezone": zone,
		"source":   source,
	}
	switch operation(args.Operation) {
	case "now":
		putInstant(result, now)
	case "add":
		moved := start.AddDate(args.Years, args.Months, args.Days+args.Weeks*7)
		putDate(result, moved)
	case "weekday":
		putDate(result, start)
	case "between":
		other, err := parseDate(args.OtherDate, now, loc)
		if err != nil {
			return nil, err
		}
		days := int(other.Sub(start).Hours() / 24)
		putDate(result, start)
		result["otherDate"] = other.Format("2006-01-02")
		result["otherWeekday"] = other.Weekday().String()
		result["days"] = days
		result["nights"] = days
	case "week":
		monday := start.AddDate(0, 0, -((int(start.Weekday()) + 6) % 7))
		sunday := monday.AddDate(0, 0, 6)
		_, week := start.ISOWeek()
		putDate(result, start)
		result["monday"] = monday.Format("2006-01-02")
		result["sunday"] = sunday.Format("2006-01-02")
		result["week"] = week
	case "next_weekday":
		target, _ := weekdayByName(args.Weekday)
		delta := (int(target) - int(start.Weekday()) + 7) % 7
		if delta == 0 {
			delta = 7
		}
		putDate(result, start.AddDate(0, 0, delta))
	}
	return result, nil
}

func operation(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	if value == "" {
		return "now"
	}
	return value
}

func parseDate(value string, now time.Time, loc *time.Location) (time.Time, error) {
	if value == "" {
		year, month, day := now.In(loc).Date()
		return time.Date(year, month, day, 0, 0, 0, 0, loc), nil
	}
	parsed, err := time.ParseInLocation("2006-01-02", value, loc)
	if err != nil {
		return time.Time{}, fmt.Errorf("date must be YYYY-MM-DD")
	}
	return parsed, nil
}

func putInstant(result map[string]any, instant time.Time) {
	putDate(result, instant)
	result["datetime"] = instant.Format(time.RFC3339)
	result["time"] = instant.Format("15:04")
	result["utcOffset"] = instant.Format("-07:00")
}

func putDate(result map[string]any, date time.Time) {
	result["date"] = date.Format("2006-01-02")
	result["weekday"] = date.Weekday().String()
	result["label"] = date.Format("Monday 2 January 2006")
}

func weekdayByName(value string) (time.Weekday, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "sunday":
		return time.Sunday, true
	case "monday":
		return time.Monday, true
	case "tuesday":
		return time.Tuesday, true
	case "wednesday":
		return time.Wednesday, true
	case "thursday":
		return time.Thursday, true
	case "friday":
		return time.Friday, true
	case "saturday":
		return time.Saturday, true
	default:
		return 0, false
	}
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
