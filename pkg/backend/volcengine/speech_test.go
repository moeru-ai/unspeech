package volcengine

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/samber/mo"
	"github.com/stretchr/testify/require"

	"github.com/moeru-ai/unspeech/pkg/apierrors"
	"github.com/moeru-ai/unspeech/pkg/backend/types"
)

type capturedV3Request struct {
	header http.Header
	body   map[string]any
}

// startV3HTTPUpstream stubs the V3 HTTP Chunked endpoint. It records the
// request and writes the given chunks, one JSON object per line.
func startV3HTTPUpstream(t *testing.T, chunks ...string) *capturedV3Request {
	t.Helper()

	captured := &capturedV3Request{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured.header = r.Header.Clone()

		raw, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read upstream body: %v", err)
		}

		err = json.Unmarshal(raw, &captured.body)
		if err != nil {
			t.Errorf("decode upstream body: %v", err)
		}

		w.Header().Set("Content-Type", "application/json")

		flusher, _ := w.(http.Flusher)
		for _, chunk := range chunks {
			_, _ = io.WriteString(w, chunk+"\n")

			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	t.Cleanup(server.Close)

	prev := v3UnidirectionalEndpoint
	v3UnidirectionalEndpoint = server.URL

	t.Cleanup(func() { v3UnidirectionalEndpoint = prev })

	return captured
}

func audioChunk(data string) string {
	return `{"code":0,"message":"","data":"` + base64.StdEncoding.EncodeToString([]byte(data)) + `"}`
}

const finishedChunk = `{"code":20000000,"message":"ok","data":null}`

func runHandleSpeech(t *testing.T, token string, opts types.SpeechRequestOptions) (*httptest.ResponseRecorder, mo.Result[any]) {
	t.Helper()

	e := echo.New()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/audio/speech", strings.NewReader("{}"))

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	result := HandleSpeech(e.NewContext(req, rec), mo.Some(opts))

	return rec, result
}

func speechOptions(model, voice string, extra map[string]any) types.SpeechRequestOptions {
	return types.SpeechRequestOptions{
		OpenAISpeechRequestOptions: types.OpenAISpeechRequestOptions{
			Input:     "你好",
			Voice:     voice,
			ExtraBody: extra,
		},
		Model: model,
	}
}

// TestHandleSpeechV1Callers keeps the V1 request shape working: an app id
// with an access token, and V1 audio fields.
func TestHandleSpeechV1Callers(t *testing.T) {
	captured := startV3HTTPUpstream(t, audioChunk("abc"), `{"code":0,"message":"","data":null,"sentence":{"text":"你好"}}`, audioChunk("def"), finishedChunk)

	rec, result := runHandleSpeech(t, "access-token", speechOptions("v1", "zh_female_cancan_mars_bigtts", map[string]any{
		"app": map[string]any{"appid": "1234567890", "cluster": "volcano_tts"},
		"audio": map[string]any{
			"speed_ratio":       1.5,
			"loudness_ratio":    0.5,
			"rate":              16000,
			"emotion":           "happy",
			"explicit_language": "zh",
		},
		"request": map[string]any{"silence_duration": 200, "reqid": "req-1"},
	}))

	require.True(t, result.IsOk(), "HandleSpeech returned %v", result.Error())
	require.Equal(t, "abcdef", rec.Body.String())
	require.Equal(t, "audio/mpeg", rec.Header().Get("Content-Type"))

	require.Equal(t, "1234567890", captured.header.Get("X-Api-App-Id"))
	require.Equal(t, "access-token", captured.header.Get("X-Api-Access-Key"))
	require.Empty(t, captured.header.Get("X-Api-Key"))
	require.Equal(t, resourceSeedTTS1, captured.header.Get("X-Api-Resource-Id"))
	require.Equal(t, "req-1", captured.header.Get("X-Api-Request-Id"))

	params, ok := captured.body["req_params"].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "你好", params["text"])
	require.Equal(t, "zh_female_cancan_mars_bigtts", params["speaker"])

	audio, ok := params["audio_params"].(map[string]any)
	require.True(t, ok)
	require.InDelta(t, 50, audio["speech_rate"], 0)
	require.InDelta(t, -50, audio["loudness_rate"], 0)
	require.InDelta(t, 16000, audio["sample_rate"], 0)
	require.Equal(t, "happy", audio["emotion"])
	require.Equal(t, "mp3", audio["format"])

	rawAdditions, ok := params["additions"].(string)
	require.True(t, ok)

	var additions map[string]any
	require.NoError(t, json.Unmarshal([]byte(rawAdditions), &additions))
	require.Equal(t, "zh", additions["explicit_language"])
	require.InDelta(t, 200, additions["silence_duration"], 0)
}

// TestHandleSpeechUsesSeedTTS2ForV2Voices covers the 2.0 voices that the V1
// endpoint could not synthesize.
func TestHandleSpeechUsesSeedTTS2ForV2Voices(t *testing.T) {
	captured := startV3HTTPUpstream(t, audioChunk("pcm"), finishedChunk)

	opts := speechOptions("", "zh_female_vv_uranus_bigtts", map[string]any{
		"context_texts": []any{"你可以说慢一点吗？"},
	})
	opts.ResponseFormat = "pcm"

	rec, result := runHandleSpeech(t, "api-key", opts)

	require.True(t, result.IsOk(), "HandleSpeech returned %v", result.Error())
	require.Equal(t, "pcm", rec.Body.String())
	require.Equal(t, "audio/pcm", rec.Header().Get("Content-Type"))
	require.Equal(t, "api-key", captured.header.Get("X-Api-Key"))
	require.Empty(t, captured.header.Get("X-Api-App-Id"))
	require.Equal(t, resourceSeedTTS2, captured.header.Get("X-Api-Resource-Id"))

	params, ok := captured.body["req_params"].(map[string]any)
	require.True(t, ok)
	require.Contains(t, params["additions"], "你可以说慢一点吗？")
}

func TestResolveResourceID(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		model string
		voice string
		extra map[string]any
		want  string
	}{
		{"explicit field wins", resourceSeedTTS2, "zh_female_cancan_mars_bigtts", map[string]any{"api_resource_id": resourceSeedTTS1Concurr}, resourceSeedTTS1Concurr},
		{"model names a resource", resourceSeedICL2, "S_custom", nil, resourceSeedICL2},
		{"v1 clone cluster", "v1", "S_custom", map[string]any{"app": map[string]any{"cluster": "volcano_icl"}}, resourceSeedICL1},
		{"catalog 1.0 voice", "v1", "zh_female_cancan_mars_bigtts", nil, resourceSeedTTS1},
		{"catalog 2.0 voice", "v1", "zh_female_vv_uranus_bigtts", nil, resourceSeedTTS2},
		{"unknown voice", "v1", "unknown", nil, resourceSeedTTS2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			require.Equal(t, tc.want, resolveResourceID(speechOptions(tc.model, tc.voice, tc.extra)))
		})
	}
}

func TestBuildV3HTTPRequestSendsSSML(t *testing.T) {
	t.Parallel()

	body, err := buildV3HTTPRequest(speechOptions("v1", "zh_female_cancan_mars_bigtts", map[string]any{
		"request":   map[string]any{"text_type": "ssml"},
		"additions": map[string]any{"silence_duration": 500},
	}))
	require.NoError(t, err)
	require.Empty(t, body.ReqParams.Text)
	require.Equal(t, "你好", body.ReqParams.SSML)
	require.JSONEq(t, `{"silence_duration":500}`, body.ReqParams.Additions)
}

func TestV3Rate(t *testing.T) {
	t.Parallel()

	ratio := func(v float64) *float64 { return &v }
	rate := 30

	require.Equal(t, 0, v3Rate(nil, nil))
	require.Equal(t, 0, v3Rate(nil, ratio(1)))
	require.Equal(t, 100, v3Rate(nil, ratio(2)))
	require.Equal(t, -50, v3Rate(nil, ratio(0.5)))
	require.Equal(t, 30, v3Rate(&rate, ratio(2)))
}

func TestHandleSpeechReportsUpstreamFailureChunk(t *testing.T) {
	startV3HTTPUpstream(t, `{"code":45000000,"message":"speaker permission denied: get resource id: access denied","data":null}`)

	_, result := runHandleSpeech(t, "api-key", speechOptions("v1", "zh_female_vv_uranus_bigtts", nil))

	require.True(t, result.IsError())

	var apiErr *apierrors.Error
	require.ErrorAs(t, result.Error(), &apiErr)
	require.Equal(t, http.StatusBadGateway, apiErr.Status)
	require.Contains(t, apiErr.Detail, "45000000")
	require.Contains(t, apiErr.Detail, "speaker permission denied")
}

func TestHandleSpeechRejectsTruncatedStream(t *testing.T) {
	startV3HTTPUpstream(t, audioChunk("abc"))

	_, result := runHandleSpeech(t, "api-key", speechOptions("v1", "zh_female_vv_uranus_bigtts", nil))

	require.True(t, result.IsError())
	require.Contains(t, result.Error().Error(), "ended before synthesis finished")
}

func TestHandleSpeechRequiresToken(t *testing.T) {
	t.Parallel()

	_, result := runHandleSpeech(t, "", speechOptions("v1", "zh_female_vv_uranus_bigtts", nil))

	require.True(t, result.IsError())
}
