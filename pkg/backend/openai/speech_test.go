package openai

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/labstack/echo/v4"
	"github.com/samber/mo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/moeru-ai/unspeech/pkg/apierrors"
	"github.com/moeru-ai/unspeech/pkg/backend/types"
)

const (
	testAuthorization = "Bearer sk-test"
	testInput         = "The blue circle is on the left."
	testVoice         = "marin"
)

// mockRealtime stubs the OpenAI Realtime WebSocket server. It records the
// request and the first two client events, then runs respond.
type mockRealtime struct {
	server *httptest.Server

	mu             sync.Mutex
	model          string
	authorization  string
	sessionUpdate  map[string]any
	responseCreate map[string]any
}

func newMockRealtime(t *testing.T, respond func(conn *websocket.Conn)) *mockRealtime {
	t.Helper()

	mock := &mockRealtime{}
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}

	mock.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mock.mu.Lock()
		mock.model = r.URL.Query().Get("model")
		mock.authorization = r.Header.Get("Authorization")
		mock.mu.Unlock()

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			t.Errorf("mock upgrade: %v", err)
			return
		}

		defer func() { _ = conn.Close() }()

		events := make([]map[string]any, 0, 2)

		for range 2 {
			var event map[string]any

			readErr := conn.ReadJSON(&event)
			if readErr != nil {
				t.Errorf("mock read client event: %v", readErr)
				return
			}

			events = append(events, event)
		}

		mock.mu.Lock()
		mock.sessionUpdate = events[0]
		mock.responseCreate = events[1]
		mock.mu.Unlock()

		respond(conn)
	}))

	previous := realtimeEndpoint
	realtimeEndpoint = strings.Replace(mock.server.URL, "http://", "ws://", 1)

	t.Cleanup(func() {
		realtimeEndpoint = previous

		mock.server.Close()
	})

	return mock
}

func (m *mockRealtime) snapshot() (string, string, map[string]any, map[string]any) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.model, m.authorization, m.sessionUpdate, m.responseCreate
}

func writeEvent(t *testing.T, conn *websocket.Conn, event map[string]any) {
	t.Helper()

	err := conn.WriteJSON(event)
	if err != nil {
		t.Errorf("mock write server event: %v", err)
	}
}

func sendAudio(t *testing.T, conn *websocket.Conn, chunks ...[]byte) {
	t.Helper()

	for _, chunk := range chunks {
		writeEvent(t, conn, map[string]any{
			"type":  "response.output_audio.delta",
			"delta": base64.StdEncoding.EncodeToString(chunk),
		})
	}
}

func sendDone(t *testing.T, conn *websocket.Conn, response map[string]any) {
	t.Helper()

	writeEvent(t, conn, map[string]any{"type": "response.done", "response": response})
}

func newSpeechOptions(t *testing.T, body map[string]any) types.SpeechRequestOptions {
	t.Helper()

	payload, err := json.Marshal(body)
	require.NoError(t, err)

	options := types.NewSpeechRequestOptions(io.NopCloser(bytes.NewReader(payload)))
	require.NoError(t, options.Error())

	return options.MustGet()
}

func runSpeech(t *testing.T, body map[string]any) (*httptest.ResponseRecorder, mo.Result[any]) {
	t.Helper()

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/v1/audio/speech", nil)
	request.Header.Set("Authorization", testAuthorization)

	echoContext := echo.New().NewContext(request, recorder)
	result := HandleSpeech(echoContext, mo.Some(newSpeechOptions(t, body)))

	return recorder, result
}

func requireAPIError(t *testing.T, result mo.Result[any], status int) *apierrors.Error {
	t.Helper()

	require.True(t, result.IsError())

	var apiErr *apierrors.Error

	require.ErrorAs(t, result.Error(), &apiErr)
	assert.Equal(t, status, apiErr.Status)

	return apiErr
}

func TestHandleSpeechReturnsWAVFromRealtime(t *testing.T) {
	first := []byte{0x01, 0x02, 0x03, 0x04}
	second := []byte{0x05, 0x06}

	mock := newMockRealtime(t, func(conn *websocket.Conn) {
		sendAudio(t, conn, first, second)
		sendDone(t, conn, map[string]any{"status": "completed"})
	})

	recorder, result := runSpeech(t, map[string]any{
		"model":        "openai/tts-1",
		"input":        testInput,
		"voice":        testVoice,
		"speed":        1.25,
		"instructions": "Calm and warm.",
	})
	require.False(t, result.IsError(), "%v", result.Error())

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "audio/wav", recorder.Header().Get(echo.HeaderContentType))

	body := recorder.Body.Bytes()
	require.Len(t, body, 44+len(first)+len(second))
	assert.Equal(t, "RIFF", string(body[0:4]))
	assert.Equal(t, "WAVE", string(body[8:12]))
	assert.Equal(t, uint16(1), binary.LittleEndian.Uint16(body[22:24]), "mono")
	assert.Equal(t, uint32(realtimeSampleRate), binary.LittleEndian.Uint32(body[24:28]))
	assert.Equal(t, uint16(realtimeBitDepth), binary.LittleEndian.Uint16(body[34:36]))
	assert.Equal(t, uint32(len(first)+len(second)), binary.LittleEndian.Uint32(body[40:44]))
	assert.Equal(t, append(append([]byte{}, first...), second...), body[44:])

	model, authorization, sessionUpdate, responseCreate := mock.snapshot()
	assert.Equal(t, realtimeSpeechModel, model, "tts-1 maps to the Realtime replacement")
	assert.Equal(t, testAuthorization, authorization)

	assert.Equal(t, "session.update", sessionUpdate["type"])

	session, _ := sessionUpdate["session"].(map[string]any)
	assert.Equal(t, "realtime", session["type"])
	assert.Equal(t, []any{"audio"}, session["output_modalities"])
	assert.Contains(t, session["instructions"], readAloudInstructions)
	assert.Contains(t, session["instructions"], "Calm and warm.")

	output, _ := session["audio"].(map[string]any)["output"].(map[string]any)
	assert.Equal(t, testVoice, output["voice"])
	assert.InDelta(t, 1.25, output["speed"], 0.0001)
	assert.Equal(t, map[string]any{"type": "audio/pcm", "rate": float64(realtimeSampleRate)}, output["format"])

	assert.Equal(t, "response.create", responseCreate["type"])

	response, _ := responseCreate["response"].(map[string]any)
	assert.Equal(t, "none", response["conversation"])
	assert.Equal(t, []any{"audio"}, response["output_modalities"])
	assert.Equal(t, []any{map[string]any{
		"type":    "message",
		"role":    "user",
		"content": []any{map[string]any{"type": "input_text", "text": testInput}},
	}}, response["input"])
}

func TestHandleSpeechStreamsPCM(t *testing.T) {
	first := []byte{0x0a, 0x0b}
	second := []byte{0x0c, 0x0d}

	newMockRealtime(t, func(conn *websocket.Conn) {
		sendAudio(t, conn, first, second)
		sendDone(t, conn, map[string]any{"status": "completed"})
	})

	recorder, result := runSpeech(t, map[string]any{
		"model":           "openai/gpt-realtime-2.1-mini",
		"input":           testInput,
		"voice":           testVoice,
		"response_format": "pcm",
	})
	require.False(t, result.IsError(), "%v", result.Error())

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.Equal(t, "audio/pcm", recorder.Header().Get(echo.HeaderContentType))
	assert.Equal(t, []byte{0x0a, 0x0b, 0x0c, 0x0d}, recorder.Body.Bytes())
}

func TestHandleSpeechMapsModels(t *testing.T) {
	cases := map[string]string{
		"openai":                            realtimeSpeechModel,
		"openai/tts-1-hd":                   realtimeSpeechModel,
		"openai/gpt-4o-mini-tts":            realtimeSpeechModel,
		"openai/gpt-4o-mini-tts-2025-03-20": realtimeSpeechModel,
		"openai/gpt-4o-mini-tts-2025-12-15": realtimeSpeechModel,
		"openai/gpt-realtime-2.1":           "gpt-realtime-2.1",
	}

	for requested, expected := range cases {
		t.Run(requested, func(t *testing.T) {
			mock := newMockRealtime(t, func(conn *websocket.Conn) {
				sendAudio(t, conn, []byte{0x01, 0x02})
				sendDone(t, conn, map[string]any{"status": "completed"})
			})

			_, result := runSpeech(t, map[string]any{"model": requested, "input": testInput, "voice": testVoice})
			require.False(t, result.IsError(), "%v", result.Error())

			model, _, _, _ := mock.snapshot()
			assert.Equal(t, expected, model)
		})
	}
}

func TestHandleSpeechRejectsBeforeConnecting(t *testing.T) {
	cases := map[string]struct {
		body    map[string]any
		pointer string
	}{
		"mp3 format":     {body: map[string]any{"response_format": "mp3"}, pointer: "/response_format"},
		"speech voice":   {body: map[string]any{"voice": "fable"}, pointer: "/voice"},
		"speed too fast": {body: map[string]any{"speed": 2.0}, pointer: "/speed"},
		"speed too slow": {body: map[string]any{"speed": 0.1}, pointer: "/speed"},
	}

	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			previous := realtimeEndpoint
			realtimeEndpoint = "ws://127.0.0.1:1/unreachable"

			t.Cleanup(func() { realtimeEndpoint = previous })

			body := map[string]any{"model": "openai/tts-1", "input": testInput, "voice": testVoice}
			maps.Copy(body, testCase.body)

			_, result := runSpeech(t, body)
			apiErr := requireAPIError(t, result, http.StatusBadRequest)
			source, ok := apiErr.Source.Get()
			require.True(t, ok)
			assert.Equal(t, testCase.pointer, source.Pointer)
		})
	}
}

func TestHandleSpeechMapsRealtimeErrorEvent(t *testing.T) {
	newMockRealtime(t, func(conn *websocket.Conn) {
		writeEvent(t, conn, map[string]any{
			"type": "error",
			"error": map[string]any{
				"type":    "invalid_request_error",
				"code":    "invalid_value",
				"message": "Invalid voice.",
				"param":   "session.audio.output.voice",
			},
		})
	})

	_, result := runSpeech(t, map[string]any{"model": "openai/tts-1", "input": testInput, "voice": "custom"})
	apiErr := requireAPIError(t, result, http.StatusBadRequest)
	assert.Contains(t, apiErr.Detail, "Invalid voice.")
	assert.Contains(t, apiErr.Detail, "session.audio.output.voice")
}

func TestHandleSpeechReportsIncompleteResponse(t *testing.T) {
	newMockRealtime(t, func(conn *websocket.Conn) {
		sendDone(t, conn, map[string]any{
			"status":         "incomplete",
			"status_details": map[string]any{"type": "incomplete", "reason": "content_filter"},
		})
	})

	_, result := runSpeech(t, map[string]any{"model": "openai/tts-1", "input": testInput, "voice": testVoice})
	apiErr := requireAPIError(t, result, http.StatusBadGateway)
	assert.Contains(t, apiErr.Detail, "incomplete")
	assert.Contains(t, apiErr.Detail, "content_filter")
}

func TestHandleSpeechReportsEmptyAudio(t *testing.T) {
	newMockRealtime(t, func(conn *websocket.Conn) {
		sendDone(t, conn, map[string]any{"status": "completed"})
	})

	_, result := runSpeech(t, map[string]any{"model": "openai/tts-1", "input": testInput, "voice": testVoice})
	apiErr := requireAPIError(t, result, http.StatusBadGateway)
	assert.Contains(t, apiErr.Detail, "no audio")
}

func TestHandleSpeechPassesHandshakeError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
		w.WriteHeader(http.StatusUnauthorized)

		_, _ = w.Write([]byte(`{"error":{"message":"Incorrect API key provided."}}`))
	}))

	previous := realtimeEndpoint
	realtimeEndpoint = strings.Replace(server.URL, "http://", "ws://", 1)

	t.Cleanup(func() {
		realtimeEndpoint = previous

		server.Close()
	})

	_, result := runSpeech(t, map[string]any{"model": "openai/tts-1", "input": testInput, "voice": testVoice})
	apiErr := requireAPIError(t, result, http.StatusUnauthorized)
	assert.Contains(t, apiErr.Detail, "Incorrect API key provided.")
}

func TestListVoicesOnlyListsRealtimeVoices(t *testing.T) {
	voices, err := ListVoices(context.Background())
	require.NoError(t, err)

	ids := make([]string, 0, len(voices))
	for _, voice := range voices {
		ids = append(ids, voice.ID)
		assert.Contains(t, voice.CompatibleModels, realtimeSpeechModel)
	}

	assert.ElementsMatch(t, realtimeVoiceIDList(), ids)

	for _, removed := range speechOnlyVoiceIDs {
		assert.NotContains(t, ids, removed)
	}
}
