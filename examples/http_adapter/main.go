package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/satorunooshie/a2ui-go"
)

const maxA2UIMessageBytes int64 = 1 << 20

type AppExtensions struct {
	ActionID        string `json:"actionId"`
	SourceMessageID string `json:"sourceMessageId"`
}

type SelectPlaceContext struct {
	PlaceID string `json:"placeId"`
}

type Server struct {
	processor *a2ui.Processor[AppExtensions]
}

type problemResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

func NewServer() (*Server, error) {
	mux := a2ui.NewMux[AppExtensions]()
	if err := mux.HandleTypedFunc("place.select", handlePlaceSelect); err != nil {
		return nil, err
	}
	if err := mux.HandleErrorFunc(handleClientError); err != nil {
		return nil, err
	}

	processor, err := a2ui.NewProcessor(
		mux,
		a2ui.WithMaxMessageBytes(maxA2UIMessageBytes),
	)
	if err != nil {
		return nil, err
	}

	return &Server{processor: processor}, nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeProblem(w, http.StatusMethodNotAllowed, "method_not_allowed", "use POST")
		return
	}
	if !isA2UIContentType(r.Header.Get("Content-Type")) {
		writeProblem(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "use application/a2ui+json")
		return
	}

	if err := s.processor.ProcessReader(r.Context(), r.Body); err != nil {
		writeA2UIProblem(w, err)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

func handlePlaceSelect(ctx context.Context, action a2ui.TypedAction[SelectPlaceContext, AppExtensions]) error {
	fmt.Printf(
		"selected place=%s surface=%s action=%s message=%s\n",
		action.Context.PlaceID,
		action.SurfaceID,
		action.Extensions.ActionID,
		action.Extensions.SourceMessageID,
	)
	return nil
}

func handleClientError(ctx context.Context, clientErr a2ui.ClientError[AppExtensions]) error {
	log.Printf(
		"A2UI client error code=%s surface=%s path=%s message=%q",
		clientErr.Code,
		clientErr.SurfaceID,
		clientErr.Path,
		clientErr.Message,
	)
	return nil
}

func writeA2UIProblem(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, a2ui.ErrMessageTooLarge):
		writeProblem(w, http.StatusRequestEntityTooLarge, "payload_too_large", "A2UI message exceeds the configured size limit")
	case errors.Is(err, a2ui.ErrInvalidMessage), errors.Is(err, a2ui.ErrUnsupportedVersion):
		writeProblem(w, http.StatusBadRequest, "invalid_a2ui_message", err.Error())
	case errors.Is(err, a2ui.ErrUnhandledAction):
		writeProblem(w, http.StatusNotFound, "unhandled_a2ui_action", err.Error())
	default:
		writeProblem(w, http.StatusInternalServerError, "a2ui_handler_failed", "failed to process A2UI message")
	}
}

func writeProblem(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(problemResponse{
		Error:   code,
		Message: message,
	}); err != nil {
		log.Printf("write HTTP problem response: %v", err)
	}
}

func isA2UIContentType(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && mediaType == a2ui.MIMEType
}

func main() {
	server, err := NewServer()
	if err != nil {
		log.Fatal(err)
	}

	validRequest := httptest.NewRequest(http.MethodPost, "/a2ui/events", strings.NewReader(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "place.select",
	    "surfaceId": "recommendations",
	    "sourceComponentId": "choice-ippudo",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {"placeId":"ippudo-ginza"},
	    "actionId": "onSelect",
	    "sourceMessageId": "msg_123"
	  }
	}`))
	validRequest.Header.Set("Content-Type", a2ui.MIMEType)
	validResponse := httptest.NewRecorder()

	server.ServeHTTP(validResponse, validRequest)
	fmt.Printf("valid status=%d\n", validResponse.Code)

	invalidRequest := httptest.NewRequest(http.MethodPost, "/a2ui/events", strings.NewReader(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "place.select",
	    "surfaceId": "recommendations",
	    "sourceComponentId": "choice-ippudo",
	    "timestamp": "2026-09-04T11:20:00Z"
	  }
	}`))
	invalidRequest.Header.Set("Content-Type", a2ui.MIMEType)
	invalidResponse := httptest.NewRecorder()

	server.ServeHTTP(invalidResponse, invalidRequest)
	fmt.Printf(
		"invalid status=%d body=%s\n",
		invalidResponse.Code,
		strings.TrimSpace(invalidResponse.Body.String()),
	)
}
