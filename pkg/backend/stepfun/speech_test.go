package stepfun

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/moeru-ai/unspeech/pkg/backend/types"
)

func TestBuildSpeechRequestForStepAudio25(t *testing.T) {
	t.Parallel()

	req, err := buildSpeechRequest(types.SpeechRequestOptions{
		OpenAISpeechRequestOptions: types.OpenAISpeechRequestOptions{
			Model:          "stepfun/" + modelStepAudio25TTS,
			Input:          "（轻声）你好",
			Voice:          "cixingnansheng",
			ResponseFormat: "mp3",
			Speed:          1.2,
			ExtraBody: map[string]any{
				"instruction": "温柔、克制、有一点笑意",
				"volume":      1.1,
				"sample_rate": 24000,
				"language":    "en",
			},
		},
		Model: modelStepAudio25TTS,
	})
	if err != nil {
		t.Fatalf("buildSpeechRequest returned error: %v", err)
	}
	if req.Model != modelStepAudio25TTS {
		t.Fatalf("Model = %q, want %q", req.Model, modelStepAudio25TTS)
	}
	if req.Instruction != "温柔、克制、有一点笑意" {
		t.Fatalf("Instruction = %q", req.Instruction)
	}
	if req.Speed != 1.2 {
		t.Fatalf("Speed = %v, want 1.2", req.Speed)
	}
	if req.Volume == nil || *req.Volume != 1.1 {
		t.Fatalf("Volume = %v, want 1.1", req.Volume)
	}
	if req.SampleRate == nil || *req.SampleRate != 24000 {
		t.Fatalf("SampleRate = %v, want 24000", req.SampleRate)
	}
	if req.Language != "en" {
		t.Fatalf("Language = %q, want %q", req.Language, "en")
	}
}

func TestBuildSpeechRequestOmitsLanguageByDefault(t *testing.T) {
	t.Parallel()

	req, err := buildSpeechRequest(types.SpeechRequestOptions{
		OpenAISpeechRequestOptions: types.OpenAISpeechRequestOptions{
			Input: "你好",
			Voice: "cixingnansheng",
		},
		Model: modelStepAudio25TTS,
	})
	if err != nil {
		t.Fatalf("buildSpeechRequest returned error: %v", err)
	}

	payload, err := json.Marshal(req)
	if err != nil {
		t.Fatalf("json.Marshal returned error: %v", err)
	}
	if strings.Contains(string(payload), `"language"`) {
		t.Fatalf("payload = %s, want no language field", payload)
	}
}

func TestBuildSpeechRequestForStepAudio3(t *testing.T) {
	t.Parallel()

	req, err := buildSpeechRequest(types.SpeechRequestOptions{
		OpenAISpeechRequestOptions: types.OpenAISpeechRequestOptions{
			Input: "（笑）你好",
			Voice: "nuanxinlizi",
			ExtraBody: map[string]any{
				"instruction":        "语气轻快，带着笑意",
				"text_normalization": "enhanced",
			},
		},
		Model: modelStepAudio3TTS,
	})
	if err != nil {
		t.Fatalf("buildSpeechRequest returned error: %v", err)
	}
	if req.Model != modelStepAudio3TTS {
		t.Fatalf("Model = %q, want %q", req.Model, modelStepAudio3TTS)
	}
	if req.Instruction != "语气轻快，带着笑意" {
		t.Fatalf("Instruction = %q", req.Instruction)
	}
	if req.TextNormalization != "enhanced" {
		t.Fatalf("TextNormalization = %q, want enhanced", req.TextNormalization)
	}
}

func TestBuildSpeechRequestRejectsVoiceLabelForInstructionModels(t *testing.T) {
	t.Parallel()

	for _, model := range []string{modelStepAudio3TTS, modelStepAudio25TTS} {
		_, err := buildSpeechRequest(types.SpeechRequestOptions{
			OpenAISpeechRequestOptions: types.OpenAISpeechRequestOptions{
				Input: "hello",
				Voice: "cixingnansheng",
				ExtraBody: map[string]any{
					"voice_label": map[string]any{"emotion": "高兴"},
				},
			},
			Model: model,
		})
		if err == nil {
			t.Fatalf("%s: buildSpeechRequest returned nil error", model)
		}
		if !strings.Contains(err.Error(), "does not support voice_label") {
			t.Fatalf("%s: error = %q", model, err.Error())
		}
	}
}

func TestBuildSpeechRequestRejectsInstructionForLegacyModels(t *testing.T) {
	t.Parallel()

	_, err := buildSpeechRequest(types.SpeechRequestOptions{
		OpenAISpeechRequestOptions: types.OpenAISpeechRequestOptions{
			Input: "hello",
			Voice: "cixingnansheng",
			ExtraBody: map[string]any{
				"instruction": "温柔",
			},
		},
		Model: modelStepTTS2,
	})
	if err == nil {
		t.Fatal("buildSpeechRequest returned nil error")
	}
	if !strings.Contains(err.Error(), "instruction is only supported") {
		t.Fatalf("error = %q", err.Error())
	}
}

func TestResolveSpeechEndpoint(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		header    string
		extraBody map[string]any
		want      string
	}{
		{
			name: "omitted profile uses the default endpoint",
			want: defaultSpeechURL,
		},
		{
			name:      "explicit default profile uses the default endpoint",
			extraBody: map[string]any{endpointProfileField: "default"},
			want:      defaultSpeechURL,
		},
		{
			name:      "step plan profile uses the step plan endpoint",
			extraBody: map[string]any{endpointProfileField: "step-plan"},
			want:      stepPlanSpeechURL,
		},
		{
			name:   "header profile selects the step plan endpoint",
			header: "step-plan",
			want:   stepPlanSpeechURL,
		},
		{
			name:      "header profile wins over the body field",
			header:    "default",
			extraBody: map[string]any{endpointProfileField: "step-plan"},
			want:      defaultSpeechURL,
		},
		{
			name:      "blank header falls back to the body field",
			header:    "  ",
			extraBody: map[string]any{endpointProfileField: "step-plan"},
			want:      stepPlanSpeechURL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := resolveSpeechEndpoint(tt.header, tt.extraBody)
			if err != nil {
				t.Fatalf("resolveSpeechEndpoint returned error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("resolveSpeechEndpoint = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResolveSpeechEndpointRejectsUnknownProfile(t *testing.T) {
	t.Parallel()

	for _, header := range []string{"", "custom-url"} {
		_, err := resolveSpeechEndpoint(header, map[string]any{
			endpointProfileField: "custom-url",
		})
		if err == nil {
			t.Fatalf("resolveSpeechEndpoint(%q) returned nil error", header)
		}
		if !strings.Contains(err.Error(), "unsupported stepfun endpoint profile") {
			t.Fatalf("error = %q", err.Error())
		}
	}
}
