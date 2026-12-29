package openai

import (
	"context"

	"github.com/labstack/echo/v4"
	"github.com/moeru-ai/unspeech/pkg/backend/types"
	"github.com/samber/mo"
)

var (
	// Text to speech - OpenAI API
	// https://platform.openai.com/docs/guides/text-to-speech#supported-languages
	languages = []types.VoiceLanguage{
		{Code: "af-ZA", Title: "Afrikaans"},
		{Code: "ar-SA", Title: "Arabic"},
		{Code: "hy-AM", Title: "Armenian"},
		{Code: "az-AZ", Title: "Azerbaijani"},
		{Code: "be-BY", Title: "Belarusian"},
		{Code: "bs-BA", Title: "Bosnian"},
		{Code: "bg-BG", Title: "Bulgarian"},
		{Code: "ca-ES", Title: "Catalan"},
		{Code: "zh-CN", Title: "Chinese"},
		{Code: "hr-HR", Title: "Croatian"},
		{Code: "cs-CZ", Title: "Czech"},
		{Code: "da-DK", Title: "Danish"},
		{Code: "nl-NL", Title: "Dutch"},
		{Code: "en-US", Title: "English"},
		{Code: "et-EE", Title: "Estonian"},
		{Code: "fi-FI", Title: "Finnish"},
		{Code: "fr-FR", Title: "French"},
		{Code: "gl-ES", Title: "Galician"},
		{Code: "de-DE", Title: "German"},
		{Code: "el-GR", Title: "Greek"},
		{Code: "he-IL", Title: "Hebrew"},
		{Code: "hi-IN", Title: "Hindi"},
		{Code: "hu-HU", Title: "Hungarian"},
		{Code: "is-IS", Title: "Icelandic"},
		{Code: "id-ID", Title: "Indonesian"},
		{Code: "it-IT", Title: "Italian"},
		{Code: "ja-JP", Title: "Japanese"},
		{Code: "kn-IN", Title: "Kannada"},
		{Code: "kk-KZ", Title: "Kazakh"},
		{Code: "ko-KR", Title: "Korean"},
		{Code: "lv-LV", Title: "Latvian"},
		{Code: "lt-LT", Title: "Lithuanian"},
		{Code: "mk-MK", Title: "Macedonian"},
		{Code: "ms-MY", Title: "Malay"},
		{Code: "mr-IN", Title: "Marathi"},
		{Code: "mi-NZ", Title: "Maori"},
		{Code: "ne-NP", Title: "Nepali"},
		{Code: "no-NO", Title: "Norwegian"},
		{Code: "fa-IR", Title: "Persian"},
		{Code: "pl-PL", Title: "Polish"},
		{Code: "pt-PT", Title: "Portuguese"},
		{Code: "ro-RO", Title: "Romanian"},
		{Code: "ru-RU", Title: "Russian"},
		{Code: "sr-RS", Title: "Serbian"},
		{Code: "sk-SK", Title: "Slovak"},
		{Code: "sl-SI", Title: "Slovenian"},
		{Code: "es-ES", Title: "Spanish"},
		{Code: "sw-KE", Title: "Swahili"},
		{Code: "sv-SE", Title: "Swedish"},
		{Code: "tl-PH", Title: "Tagalog"},
		{Code: "ta-IN", Title: "Tamil"},
		{Code: "th-TH", Title: "Thai"},
		{Code: "tr-TR", Title: "Turkish"},
		{Code: "uk-UA", Title: "Ukrainian"},
		{Code: "ur-PK", Title: "Urdu"},
		{Code: "vi-VN", Title: "Vietnamese"},
		{Code: "cy-GB", Title: "Welsh"},
	}

	// Realtime returns PCM16 at 24 kHz, so this backend returns it raw or in a
	// WAV header. See responseFormatContentTypes in speech.go.
	formats = []types.VoiceFormat{
		{Name: "WAV", Extension: ".wav", MimeType: "audio/wav", SampleRate: realtimeSampleRate, Bitrate: realtimeBitDepth, FormatCode: string(responseFormatWAV)},
		{Name: "PCM", Extension: ".pcm", MimeType: "audio/pcm", SampleRate: realtimeSampleRate, Bitrate: realtimeBitDepth, FormatCode: string(responseFormatPCM)},
	}

	// Built-in Realtime voices.
	// https://developers.openai.com/api/docs/guides/realtime-conversations#voice-options
	// Only the voices that the Speech API guide plays have a preview clip.
	realtimeVoices = []struct {
		ID, Name   string
		HasPreview bool
	}{
		{"alloy", "Alloy", true},
		{"ash", "Ash", true},
		{"ballad", "Ballad", false},
		{"coral", "Coral", true},
		{"echo", "Echo", true},
		{"sage", "Sage", true},
		{"shimmer", "Shimmer", true},
		{"verse", "Verse", false},
		{"marin", "Marin", false},
		{"cedar", "Cedar", false},
	}

	// speechOnlyVoiceIDs worked on tts-1 and tts-1-hd but not on Realtime.
	// https://developers.openai.com/api/docs/guides/text-to-speech#voice-options
	speechOnlyVoiceIDs = []string{"fable", "nova", "onyx"}

	// compatibleModels lists the Realtime model and the Speech API model names
	// that this backend maps to it.
	compatibleModels = []string{
		realtimeSpeechModel,
		"tts-1",
		"tts-1-hd",
		"gpt-4o-mini-tts",
	}
)

func realtimeVoiceIDList() []string {
	ids := make([]string, len(realtimeVoices))
	for i, v := range realtimeVoices {
		ids[i] = v.ID
	}

	return ids
}

// ListVoices returns the static list of OpenAI Realtime voices.
// OpenAI's voice catalog is not fetched from an API — it's documented static data,
// so this function is credential-free and always succeeds.
func ListVoices(_ context.Context) ([]types.Voice, error) {
	voices := make([]types.Voice, len(realtimeVoices))
	for i, v := range realtimeVoices {
		previewURL := ""
		if v.HasPreview {
			previewURL = "https://cdn.openai.com/API/docs/audio/" + v.ID + ".wav"
		}

		voices[i] = types.Voice{
			ID:                v.ID,
			Name:              v.Name,
			Description:       "",
			Labels:            map[string]any{},
			Tags:              make([]string, 0),
			Languages:         languages,
			Formats:           formats,
			CompatibleModels:  compatibleModels,
			PredefinedOptions: nil,
			PreviewAudioURL:   previewURL,
		}
	}

	return voices, nil
}

func HandleVoices(c echo.Context, _ mo.Option[types.VoicesRequestOptions]) mo.Result[any] {
	voices, err := ListVoices(c.Request().Context())
	if err != nil {
		return mo.Err[any](err)
	}

	return mo.Ok[any](types.ListVoicesResponse{Voices: voices})
}
