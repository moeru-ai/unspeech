package stepfun

import (
	"context"
	"slices"
	"testing"
)

func TestListVoicesIncludesStepfunSystemVoice(t *testing.T) {
	t.Parallel()

	voices, err := ListVoices(context.Background())
	if err != nil {
		t.Fatalf("ListVoices returned error: %v", err)
	}

	for _, voice := range voices {
		if voice.ID != "cixingnansheng" {
			continue
		}

		if voice.Name != "磁性男声" {
			t.Fatalf("Name = %q", voice.Name)
		}
		if len(voice.Formats) == 0 {
			t.Fatal("Formats is empty")
		}
		if !slices.Equal(voice.CompatibleModels, []string{modelStepAudio3TTS, modelStepAudio25TTS, modelStepTTS2, modelStepTTSMini}) {
			t.Fatalf("CompatibleModels = %v", voice.CompatibleModels)
		}

		return
	}

	t.Fatal("cixingnansheng voice not found")
}

func TestListVoicesHasUniqueIDsAndStepAudio3Support(t *testing.T) {
	t.Parallel()

	voices, err := ListVoices(context.Background())
	if err != nil {
		t.Fatalf("ListVoices returned error: %v", err)
	}

	seen := make(map[string]bool, len(voices))
	for _, voice := range voices {
		if seen[voice.ID] {
			t.Fatalf("duplicate voice id %q", voice.ID)
		}

		seen[voice.ID] = true

		// Every official voice supports the recommended stepaudio-3-tts model.
		if !slices.Contains(voice.CompatibleModels, modelStepAudio3TTS) {
			t.Fatalf("voice %q CompatibleModels = %v", voice.ID, voice.CompatibleModels)
		}
	}

	if !seen["nuanxinlizi"] {
		t.Fatal("stepaudio-3-tts voice nuanxinlizi not found")
	}
}
