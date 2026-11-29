package openai

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/verikod/hector/pkg/model"
)

func TestBuildRequestHonorsTemperatureSwitch(t *testing.T) {
	temp := 0.7
	on := true
	off := false

	tests := []struct {
		name    string
		model   string
		enabled *bool
		temp    *float64
		req     *model.GenerateConfig
		wantNil bool
		want    float64
	}{
		{
			name:    "gpt-5.2 omits temperature when it is not configured",
			model:   "gpt-5.2",
			wantNil: true,
		},
		{
			name:    "disabled switch omits a configured temperature",
			model:   "gpt-5.2",
			enabled: &off,
			temp:    &temp,
			wantNil: true,
		},
		{
			name:    "enabled switch sends temperature for a reasoning model name",
			model:   "gpt-5",
			enabled: &on,
			temp:    &temp,
			want:    0.7,
		},
		{
			name:  "unset switch still sends an explicit temperature",
			model: "gpt-4o",
			temp:  &temp,
			want:  0.7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := New(Config{
				APIKey:             "sk-test",
				Model:              tt.model,
				Temperature:        tt.temp,
				TemperatureEnabled: tt.enabled,
			})
			if err != nil {
				t.Fatal(err)
			}

			apiReq := client.buildRequest(&model.Request{Config: tt.req}, false)
			body, err := json.Marshal(apiReq)
			if err != nil {
				t.Fatal(err)
			}
			if tt.wantNil {
				if apiReq.Temperature != nil || strings.Contains(string(body), "temperature") {
					t.Fatalf("temperature was sent: %s", body)
				}
				return
			}
			if apiReq.Temperature == nil || *apiReq.Temperature != tt.want {
				t.Fatalf("temperature = %v, want %v", apiReq.Temperature, tt.want)
			}
		})
	}
}
