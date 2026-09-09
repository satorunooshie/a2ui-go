package a2ui_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/satorunooshie/a2ui-go"
)

func TestProcessorDispatchesByActionName(t *testing.T) {
	mux := a2ui.NewMux[a2ui.Extensions]()

	var called bool
	if err := mux.HandleFunc("save", func(ctx context.Context, action a2ui.Action[a2ui.Extensions]) error {
		called = true
		if action.SurfaceID != "main" || action.SourceComponentID != "save-button" {
			t.Fatalf("unexpected ids: %q %q", action.SurfaceID, action.SourceComponentID)
		}
		if string(action.Extensions["actionId"]) != `"onSave"` {
			t.Fatalf("extensions = %#v", action.Extensions)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	p, err := a2ui.NewProcessor(mux)
	if err != nil {
		t.Fatal(err)
	}

	err = p.Process(context.Background(), []byte(`{
	  "version": "v0.9.1",
	  "action": {
		    "name": "save",
		    "surfaceId": "main",
		    "sourceComponentId": "save-button",
		    "actionId": "onSave",
		    "timestamp": "2026-09-04T11:20:00Z",
		    "context": {}
		  }
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("handler was not called")
	}
}

func TestProcessorDispatchesTypedActionWithExtensions(t *testing.T) {
	type extensions struct {
		ActionID        string `json:"actionId"`
		SourceMessageID string `json:"sourceMessageId"`
	}
	type contextPayload struct {
		IntentID string `json:"intentId"`
	}

	mux := a2ui.NewMux[extensions]()

	var called bool
	if err := mux.HandleTypedFunc("sendMessageIntent", func(ctx context.Context, action a2ui.TypedAction[contextPayload, extensions]) error {
		called = true
		if action.Context.IntentID != "ippudo-ginza" {
			t.Fatalf("context = %#v", action.Context)
		}
		if action.Extensions.ActionID != "onSelect" || action.Extensions.SourceMessageID != "msg_123" {
			t.Fatalf("extensions = %#v", action.Extensions)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	p, err := a2ui.NewProcessor(mux)
	if err != nil {
		t.Fatal(err)
	}

	err = p.Process(context.Background(), []byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "sendMessageIntent",
	    "surfaceId": "surface_1",
	    "sourceComponentId": "choice_1",
	    "actionId": "onSelect",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {"intentId":"ippudo-ginza"},
	    "sourceMessageId":"msg_123"
	  }
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("handler was not called")
	}
}

func TestProcessorProcessReaderDispatchesByActionName(t *testing.T) {
	mux := a2ui.NewMux[a2ui.Extensions]()

	var called bool
	if err := mux.HandleFunc("save", func(ctx context.Context, action a2ui.Action[a2ui.Extensions]) error {
		called = true
		if action.SurfaceID != "main" {
			t.Fatalf("surface = %q", action.SurfaceID)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	p, err := a2ui.NewProcessor(mux)
	if err != nil {
		t.Fatal(err)
	}

	err = p.ProcessReader(context.Background(), strings.NewReader(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "save",
	    "surfaceId": "main",
	    "sourceComponentId": "save-button",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {}
	  }
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("handler was not called")
	}
}

func TestProcessorProcessListDispatchesInOrder(t *testing.T) {
	var calls []a2ui.ActionName
	handler := a2ui.HandlerFunc[a2ui.Extensions](func(ctx context.Context, msg a2ui.Message[a2ui.Extensions]) error {
		action, ok := msg.Action()
		if !ok {
			t.Fatalf("got %s, want action", msg.Kind())
		}
		calls = append(calls, action.Name)
		return nil
	})

	p, err := a2ui.NewProcessor(handler)
	if err != nil {
		t.Fatal(err)
	}

	err = p.ProcessList(context.Background(), []byte(`[
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "first",
	      "surfaceId": "main",
	      "sourceComponentId": "first-button",
	      "timestamp": "2026-09-04T11:20:00Z",
	      "context": {}
	    }
	  },
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "second",
	      "surfaceId": "main",
	      "sourceComponentId": "second-button",
	      "timestamp": "2026-09-04T11:20:01Z",
	      "context": {}
	    }
	  }
	]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(calls) != 2 {
		t.Fatalf("calls = %v, want [first second]", calls)
	}
	if got := strings.Join([]string{string(calls[0]), string(calls[1])}, ","); got != "first,second" {
		t.Fatalf("calls = %v, want [first second]", calls)
	}
}

func TestProcessorProcessListContinuesAfterHandlerError(t *testing.T) {
	wantErr := errors.New("handler failed")
	var calls int
	handler := a2ui.HandlerFunc[a2ui.Extensions](func(ctx context.Context, msg a2ui.Message[a2ui.Extensions]) error {
		calls++
		if calls == 1 {
			return wantErr
		}
		return nil
	})

	p, err := a2ui.NewProcessor(handler)
	if err != nil {
		t.Fatal(err)
	}

	err = p.ProcessList(context.Background(), []byte(`[
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "first",
	      "surfaceId": "main",
	      "sourceComponentId": "first-button",
	      "timestamp": "2026-09-04T11:20:00Z",
	      "context": {}
	    }
	  },
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "second",
	      "surfaceId": "main",
	      "sourceComponentId": "second-button",
	      "timestamp": "2026-09-04T11:20:01Z",
	      "context": {}
	    }
	  }
	]`))
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want handler error", err)
	}
	if !errors.Is(err, a2ui.ErrMessageListFailed) {
		t.Fatalf("err = %v, want ErrMessageListFailed", err)
	}
	var listErr *a2ui.MessageListError
	if !errors.As(err, &listErr) {
		t.Fatalf("err = %T, want MessageListError", err)
	}
	if len(listErr.Items) != 1 || listErr.Items[0].Index != 0 {
		t.Fatalf("MessageListError.Items = %#v", listErr.Items)
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
}

func TestProcessorProcessListContinuesAfterInvalidMessage(t *testing.T) {
	var calls []a2ui.ActionName
	handler := a2ui.HandlerFunc[a2ui.Extensions](func(ctx context.Context, msg a2ui.Message[a2ui.Extensions]) error {
		action, ok := msg.Action()
		if !ok {
			t.Fatalf("got %s, want action", msg.Kind())
		}
		calls = append(calls, action.Name)
		return nil
	})

	p, err := a2ui.NewProcessor(handler)
	if err != nil {
		t.Fatal(err)
	}

	err = p.ProcessList(context.Background(), []byte(`[
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "first",
	      "surfaceId": "main",
	      "sourceComponentId": "first-button",
	      "timestamp": "2026-09-04T11:20:00Z",
	      "context": {}
	    }
	  },
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "broken"
	    }
	  },
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "third",
	      "surfaceId": "main",
	      "sourceComponentId": "third-button",
	      "timestamp": "2026-09-04T11:20:02Z",
	      "context": {}
	    }
	  }
	]`))
	if !errors.Is(err, a2ui.ErrMessageListFailed) {
		t.Fatalf("err = %v, want ErrMessageListFailed", err)
	}
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("err = %v, want ErrInvalidMessage", err)
	}
	var listErr *a2ui.MessageListError
	if !errors.As(err, &listErr) {
		t.Fatalf("err = %T, want MessageListError", err)
	}
	if len(listErr.Items) != 1 || listErr.Items[0].Index != 1 {
		t.Fatalf("MessageListError.Items = %#v", listErr.Items)
	}
	if len(calls) != 2 {
		t.Fatalf("calls = %v, want [first third]", calls)
	}
	if got := strings.Join([]string{string(calls[0]), string(calls[1])}, ","); got != "first,third" {
		t.Fatalf("calls = %v, want [first third]", calls)
	}
}

func TestProcessorProcessListReaderDispatches(t *testing.T) {
	var called bool
	handler := a2ui.HandlerFunc[a2ui.Extensions](func(ctx context.Context, msg a2ui.Message[a2ui.Extensions]) error {
		called = true
		if msg.Kind() != a2ui.KindAction {
			t.Fatalf("kind = %s, want action", msg.Kind())
		}
		return nil
	})

	p, err := a2ui.NewProcessor(handler)
	if err != nil {
		t.Fatal(err)
	}

	err = p.ProcessListReader(context.Background(), strings.NewReader(`[
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "save",
	      "surfaceId": "main",
	      "sourceComponentId": "save-button",
	      "timestamp": "2026-09-04T11:20:00Z",
	      "context": {}
	    }
	  }
	]`))
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("handler was not called")
	}
}

func TestProcessorProcessWrapperDispatches(t *testing.T) {
	var called bool
	handler := a2ui.HandlerFunc[a2ui.Extensions](func(ctx context.Context, msg a2ui.Message[a2ui.Extensions]) error {
		called = true
		if msg.Kind() != a2ui.KindAction {
			t.Fatalf("kind = %s, want action", msg.Kind())
		}
		return nil
	})

	p, err := a2ui.NewProcessor(handler)
	if err != nil {
		t.Fatal(err)
	}

	err = p.ProcessWrapper(context.Background(), []byte(`{
	  "messages": [
	    {
	      "version": "v0.9.1",
	      "action": {
	        "name": "save",
	        "surfaceId": "main",
	        "sourceComponentId": "save-button",
	        "timestamp": "2026-09-04T11:20:00Z",
	        "context": {}
	      }
	    }
	  ]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("handler was not called")
	}
}

func TestProcessorProcessWrapperReaderDispatches(t *testing.T) {
	var called bool
	handler := a2ui.HandlerFunc[a2ui.Extensions](func(ctx context.Context, msg a2ui.Message[a2ui.Extensions]) error {
		called = true
		if msg.Kind() != a2ui.KindError {
			t.Fatalf("kind = %s, want error", msg.Kind())
		}
		return nil
	})

	p, err := a2ui.NewProcessor(handler)
	if err != nil {
		t.Fatal(err)
	}

	err = p.ProcessWrapperReader(context.Background(), strings.NewReader(`{
	  "messages": [
	    {
	      "version": "v0.9.1",
	      "error": {
	        "code": "RENDER_FAILED",
	        "surfaceId": "main",
	        "message": "renderer failed"
	      }
	    }
	  ]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("handler was not called")
	}
}

func TestMuxReturnsUnhandledAction(t *testing.T) {
	mux := a2ui.NewMux[a2ui.Extensions]()
	p, err := a2ui.NewProcessor(mux)
	if err != nil {
		t.Fatal(err)
	}

	err = p.Process(context.Background(), []byte(`{
	  "version": "v0.9.1",
	  "action": {
		    "name": "unknown",
		    "surfaceId": "main",
		    "sourceComponentId": "x",
		    "actionId": "onSelect",
		    "timestamp": "2026-09-04T11:20:00Z",
		    "context": {}
		  }
	}`))
	if !errors.Is(err, a2ui.ErrUnhandledAction) {
		t.Fatalf("err = %v", err)
	}
}

func TestMuxRegistrationErrors(t *testing.T) {
	mux := a2ui.NewMux[a2ui.Extensions]()

	if err := mux.HandleFunc("", func(context.Context, a2ui.Action[a2ui.Extensions]) error { return nil }); !errors.Is(err, a2ui.ErrInvalidRegistration) {
		t.Fatalf("empty name err = %v", err)
	}
	if err := mux.HandleFunc("save", nil); !errors.Is(err, a2ui.ErrInvalidRegistration) {
		t.Fatalf("nil handler err = %v", err)
	}
	if err := mux.HandleFunc("save", func(context.Context, a2ui.Action[a2ui.Extensions]) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := mux.HandleFunc("save", func(context.Context, a2ui.Action[a2ui.Extensions]) error { return nil }); !errors.Is(err, a2ui.ErrInvalidRegistration) {
		t.Fatalf("duplicate err = %v", err)
	}
}

func TestProcessorRejectsNilHandler(t *testing.T) {
	_, err := a2ui.NewProcessor[a2ui.Extensions](nil)
	if !errors.Is(err, a2ui.ErrInvalidRegistration) {
		t.Fatalf("err = %v", err)
	}
}

func TestMuxReturnsInvalidActionContext(t *testing.T) {
	type contextPayload struct {
		IntentID string `json:"intentId"`
	}

	mux := a2ui.NewMux[a2ui.Extensions]()
	if err := mux.HandleTypedFunc("send", func(ctx context.Context, action a2ui.TypedAction[contextPayload, a2ui.Extensions]) error {
		t.Fatal("handler should not be called")
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	p, err := a2ui.NewProcessor(mux)
	if err != nil {
		t.Fatal(err)
	}

	err = p.Process(context.Background(), []byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "send",
	    "surfaceId": "main",
	    "sourceComponentId": "send-button",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {
	      "unexpected": "field"
	    }
	  }
	}`))
	if !errors.Is(err, a2ui.ErrInvalidActionContext) {
		t.Fatalf("err = %v, want ErrInvalidActionContext", err)
	}

	var contextErr *a2ui.ActionContextError
	if !errors.As(err, &contextErr) {
		t.Fatalf("err = %T, want ActionContextError", err)
	}
	if contextErr.Name != "send" || contextErr.SurfaceID != "main" || contextErr.ComponentID != "send-button" {
		t.Fatalf("context error = %#v", contextErr)
	}
}
