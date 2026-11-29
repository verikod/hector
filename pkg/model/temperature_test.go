package model

import "testing"

func TestResolveTemperature(t *testing.T) {
	temp := 0.2
	requestTemp := 0.4
	on := true
	off := false

	tests := []struct {
		name    string
		enabled *bool
		model   *float64
		req     *GenerateConfig
		wantNil bool
		want    float64
	}{
		{name: "unset switch and unset value omits", wantNil: true},
		{name: "unset switch sends configured value", model: &temp, want: 0.2},
		{name: "disabled omits configured value", enabled: &off, model: &temp, wantNil: true},
		{name: "enabled without value uses default", enabled: &on, want: DefaultTemperature},
		{name: "enabled sends configured value", enabled: &on, model: &temp, want: 0.2},
		{
			name:    "request switch off overrides model value",
			enabled: &on,
			model:   &temp,
			req:     &GenerateConfig{TemperatureEnabled: &off, Temperature: &requestTemp},
			wantNil: true,
		},
		{
			name:  "request value is used when switch allows it",
			model: &temp,
			req:   &GenerateConfig{Temperature: &requestTemp},
			want:  0.4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveTemperature(tt.enabled, tt.model, tt.req)
			if tt.wantNil {
				if got != nil {
					t.Fatalf("temperature = %v, want omitted", *got)
				}
				return
			}
			if got == nil || *got != tt.want {
				t.Fatalf("temperature = %v, want %v", got, tt.want)
			}
		})
	}
}
