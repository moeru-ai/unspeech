package openai

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gorilla/websocket"

	"github.com/moeru-ai/unspeech/pkg/apierrors"
	"github.com/moeru-ai/unspeech/pkg/utils"
)

// realtimeEndpoint is the OpenAI Realtime WebSocket endpoint. The model goes
// in the `model` query parameter.
// https://developers.openai.com/api/docs/guides/realtime-websocket
var realtimeEndpoint = "wss://api.openai.com/v1/realtime"

const (
	// Realtime returns PCM16 mono audio. audio/pcm only supports 24 kHz.
	// https://developers.openai.com/api/reference/resources/realtime/client-events#response.create
	realtimeSampleRate = 24000
	// realtimeBitDepth is the sample size of Realtime PCM16 audio.
	realtimeBitDepth = 16

	// realtimeReadTimeout bounds the wait for each upstream event, so a stalled
	// upstream ends the request instead of holding it open.
	realtimeReadTimeout = 30 * time.Second

	// readAloudInstructions follows the OpenAI text-to-speech guide for
	// Realtime. The model can still change words, which the guide also notes.
	// https://developers.openai.com/api/docs/guides/text-to-speech#generate-speech-with-realtime
	readAloudInstructions = "Read the supplied text aloud exactly as written. Do not add, remove, or answer anything."
)

type realtimeEventType string

const (
	realtimeEventSessionUpdate  realtimeEventType = "session.update"
	realtimeEventResponseCreate realtimeEventType = "response.create"
	realtimeEventError          realtimeEventType = "error"
	realtimeEventAudioDelta     realtimeEventType = "response.output_audio.delta"
	realtimeEventResponseDone   realtimeEventType = "response.done"
)

type realtimeResponseStatus string

const (
	realtimeResponseStatusCompleted realtimeResponseStatus = "completed"
)

type realtimeErrorType string

const (
	realtimeErrorTypeInvalidRequest realtimeErrorType = "invalid_request_error"
)

type realtimeAudioFormat struct {
	Type string `json:"type"`
	Rate int    `json:"rate"`
}

type realtimeAudioOutput struct {
	Format realtimeAudioFormat `json:"format"`
	Voice  string              `json:"voice,omitempty"`
	Speed  float64             `json:"speed,omitempty"`
}

type realtimeAudioConfig struct {
	Output realtimeAudioOutput `json:"output"`
}

type realtimeSession struct {
	Type             string              `json:"type"`
	OutputModalities []string            `json:"output_modalities"`
	Instructions     string              `json:"instructions"`
	Audio            realtimeAudioConfig `json:"audio"`
}

type realtimeSessionUpdateEvent struct {
	Type    realtimeEventType `json:"type"`
	Session realtimeSession   `json:"session"`
}

type realtimeInputContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type realtimeInputMessage struct {
	Type    string                 `json:"type"`
	Role    string                 `json:"role"`
	Content []realtimeInputContent `json:"content"`
}

type realtimeResponse struct {
	Conversation     string                 `json:"conversation"`
	OutputModalities []string               `json:"output_modalities"`
	Input            []realtimeInputMessage `json:"input"`
}

type realtimeResponseCreateEvent struct {
	Type     realtimeEventType `json:"type"`
	Response realtimeResponse  `json:"response"`
}

type realtimeError struct {
	Type    realtimeErrorType `json:"type"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Param   string            `json:"param"`
}

type realtimeStatusDetails struct {
	Reason string         `json:"reason"`
	Error  *realtimeError `json:"error"`
}

type realtimeResponseResult struct {
	Status        realtimeResponseStatus `json:"status"`
	StatusDetails *realtimeStatusDetails `json:"status_details"`
}

type realtimeServerEvent struct {
	Type     realtimeEventType       `json:"type"`
	Delta    string                  `json:"delta"`
	Error    *realtimeError          `json:"error"`
	Response *realtimeResponseResult `json:"response"`
}

// realtimeSpeechRequest is one text-to-speech job on a Realtime session.
type realtimeSpeechRequest struct {
	Model         string
	Input         string
	Voice         string
	Speed         float64
	Instructions  string
	Authorization string
}

// synthesizeRealtime opens a Realtime session, asks for one out-of-band audio
// response that reads Input, and calls onAudio with each PCM16 24 kHz chunk in
// order. It returns after `response.done` reports `completed`.
func synthesizeRealtime(ctx context.Context, req realtimeSpeechRequest, onAudio func([]byte) error) *apierrors.Error {
	endpoint, err := url.Parse(realtimeEndpoint)
	if err != nil {
		return apierrors.NewErrInternal().WithDetail(err.Error()).WithError(err).WithCaller()
	}

	query := endpoint.Query()
	query.Set("model", req.Model)

	endpoint.RawQuery = query.Encode()

	headers := http.Header{}
	headers.Set("Authorization", req.Authorization)

	conn, resp, err := websocket.DefaultDialer.DialContext(ctx, endpoint.String(), headers)
	if err != nil {
		return handshakeError(resp, err)
	}

	defer func() {
		_ = resp.Body.Close()
		_ = conn.Close()
	}()

	// gorilla/websocket reads do not watch the context. Close the connection
	// when the caller goes away so the read loop below returns.
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()

	err = conn.WriteJSON(realtimeSessionUpdateEvent{
		Type: realtimeEventSessionUpdate,
		Session: realtimeSession{
			Type:             "realtime",
			OutputModalities: []string{"audio"},
			Instructions:     req.Instructions,
			Audio: realtimeAudioConfig{
				Output: realtimeAudioOutput{
					Format: realtimeAudioFormat{Type: "audio/pcm", Rate: realtimeSampleRate},
					Voice:  req.Voice,
					Speed:  req.Speed,
				},
			},
		},
	})
	if err != nil {
		return apierrors.NewErrBadGateway().WithDetail(err.Error()).WithError(err).WithCaller()
	}

	err = conn.WriteJSON(realtimeResponseCreateEvent{
		Type: realtimeEventResponseCreate,
		Response: realtimeResponse{
			// An out-of-band response keeps the text out of the session's
			// conversation, so the model reads it instead of replying to it.
			Conversation:     "none",
			OutputModalities: []string{"audio"},
			Input: []realtimeInputMessage{{
				Type:    "message",
				Role:    "user",
				Content: []realtimeInputContent{{Type: "input_text", Text: req.Input}},
			}},
		},
	})
	if err != nil {
		return apierrors.NewErrBadGateway().WithDetail(err.Error()).WithError(err).WithCaller()
	}

	return readRealtimeAudio(ctx, conn, onAudio)
}

func readRealtimeAudio(ctx context.Context, conn *websocket.Conn, onAudio func([]byte) error) *apierrors.Error {
	for {
		_ = conn.SetReadDeadline(time.Now().Add(realtimeReadTimeout))

		_, message, err := conn.ReadMessage()
		if err != nil {
			if ctx.Err() != nil {
				return apierrors.NewErrUnavailable().WithDetail(ctx.Err().Error()).WithError(ctx.Err()).WithCaller()
			}

			return apierrors.NewErrBadGateway().
				WithDetail("OpenAI Realtime connection ended before the audio was complete: " + err.Error()).
				WithError(err).
				WithCaller()
		}

		var event realtimeServerEvent

		err = json.Unmarshal(message, &event)
		if err != nil {
			return apierrors.NewErrBadGateway().WithDetail(err.Error()).WithError(err).WithCaller()
		}

		switch event.Type { //nolint:exhaustive // Other server events carry nothing a speech response needs.
		case realtimeEventError:
			return realtimeEventErrorToAPIError(event.Error)
		case realtimeEventAudioDelta:
			chunk, decodeErr := base64.StdEncoding.DecodeString(event.Delta)
			if decodeErr != nil {
				return apierrors.NewErrBadGateway().WithDetail(decodeErr.Error()).WithError(decodeErr).WithCaller()
			}

			writeErr := onAudio(chunk)
			if writeErr != nil {
				return apierrors.NewErrInternal().WithDetail(writeErr.Error()).WithError(writeErr).WithCaller()
			}
		case realtimeEventResponseDone:
			return responseDoneToAPIError(event.Response)
		}
	}
}

func handshakeError(resp *http.Response, err error) *apierrors.Error {
	if resp == nil {
		return apierrors.NewErrBadGateway().WithDetail(err.Error()).WithError(err).WithCaller()
	}

	defer func() { _ = resp.Body.Close() }()

	detail := err.Error()

	jsonErr, parseErr := utils.NewJSONResponseError(resp.StatusCode, resp.Body).Get()
	if parseErr == nil {
		detail = jsonErr.Error()
	}

	return apierrors.NewUpstreamError(resp.StatusCode).WithDetail(detail).WithCaller()
}

func realtimeEventErrorToAPIError(realtimeErr *realtimeError) *apierrors.Error {
	if realtimeErr == nil {
		return apierrors.NewErrBadGateway().WithDetail("OpenAI Realtime sent an error event without details").WithCaller()
	}

	detail := describeRealtimeError(realtimeErr)

	if realtimeErr.Type == realtimeErrorTypeInvalidRequest {
		return apierrors.NewUpstreamError(http.StatusBadRequest).WithDetail(detail).WithCaller()
	}

	return apierrors.NewUpstreamError(http.StatusBadGateway).WithDetail(detail).WithCaller()
}

func responseDoneToAPIError(result *realtimeResponseResult) *apierrors.Error {
	if result == nil {
		return apierrors.NewErrBadGateway().WithDetail("OpenAI Realtime sent response.done without a response").WithCaller()
	}

	if result.Status == realtimeResponseStatusCompleted {
		return nil
	}

	parts := []string{fmt.Sprintf("OpenAI Realtime response ended with status %q", result.Status)}

	if result.StatusDetails != nil {
		if result.StatusDetails.Reason != "" {
			parts = append(parts, "reason "+result.StatusDetails.Reason)
		}

		if result.StatusDetails.Error != nil {
			parts = append(parts, describeRealtimeError(result.StatusDetails.Error))
		}
	}

	return apierrors.NewUpstreamError(http.StatusBadGateway).WithDetail(strings.Join(parts, ": ")).WithCaller()
}

func describeRealtimeError(realtimeErr *realtimeError) string {
	parts := []string{}

	if realtimeErr.Type != "" {
		parts = append(parts, string(realtimeErr.Type))
	}

	if realtimeErr.Code != "" {
		parts = append(parts, realtimeErr.Code)
	}

	if realtimeErr.Param != "" {
		parts = append(parts, "param "+realtimeErr.Param)
	}

	if len(parts) == 0 {
		return realtimeErr.Message
	}

	return strings.Join(parts, ", ") + ": " + realtimeErr.Message
}
