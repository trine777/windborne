package main

import "testing"

func TestRealLLMRequired(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    bool
		wantErr bool
	}{
		{name: "unset"},
		{name: "true", value: "true", want: true},
		{name: "false", value: "false"},
		{name: "invalid", value: "required", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("FORGE_REQUIRE_REAL_LLM", tc.value)
			got, err := realLLMRequired()
			if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Fatalf("required = %v, want %v", got, tc.want)
			}
		})
	}
}
