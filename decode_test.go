package a2ui_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/satorunooshie/a2ui-go"
)

func TestDecodeAction(t *testing.T) {
	msg, err := a2ui.Decode[a2ui.Extensions]([]byte(`{
	  "version": "v0.9.1",
		  "action": {
		    "name": "checkout.submit",
		    "surfaceId": "checkout",
		    "sourceComponentId": "submit",
		    "timestamp": "2026-09-04T11:20:00Z",
		    "context": {"orderId":"ord_123","confirm":true}
		  }
		}`))
	if err != nil {
		t.Fatal(err)
	}

	action, ok := msg.Action()
	if !ok {
		t.Fatalf("got %s, want action", msg.Kind())
	}

	if action.SurfaceID != "checkout" {
		t.Fatalf("surface = %q", action.SurfaceID)
	}
	if action.SourceComponentID != "submit" {
		t.Fatalf("component = %q", action.SourceComponentID)
	}

	type input struct {
		OrderID string `json:"orderId"`
		Confirm bool   `json:"confirm"`
	}
	typed, err := action.WithContext[input]()
	if err != nil {
		t.Fatal(err)
	}
	got := typed.Context
	if got.OrderID != "ord_123" || !got.Confirm {
		t.Fatalf("context = %#v", got)
	}
}

func TestDecodeActionMessageAccessors(t *testing.T) {
	msg, err := a2ui.Decode[a2ui.Extensions]([]byte(`{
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

	if msg.Kind() != a2ui.KindAction {
		t.Fatalf("kind = %s, want action", msg.Kind())
	}
	if _, ok := msg.Action(); !ok {
		t.Fatal("Action() ok = false, want true")
	}
	if _, ok := msg.ClientError(); ok {
		t.Fatal("ClientError() ok = true, want false")
	}
}

func TestDecodeClientErrorMessageAccessors(t *testing.T) {
	msg, err := a2ui.Decode[a2ui.Extensions]([]byte(`{
	  "version": "v0.9.1",
	  "error": {
	    "code": "RENDER_FAILED",
	    "surfaceId": "main",
	    "message": "renderer failed"
	  }
	}`))
	if err != nil {
		t.Fatal(err)
	}

	if msg.Kind() != a2ui.KindError {
		t.Fatalf("kind = %s, want error", msg.Kind())
	}
	if _, ok := msg.Action(); ok {
		t.Fatal("Action() ok = true, want false")
	}
	if _, ok := msg.ClientError(); !ok {
		t.Fatal("ClientError() ok = false, want true")
	}
}

func TestDecodeActionWithTypedExtensions(t *testing.T) {
	type extensions struct {
		ActionID        string `json:"actionId"`
		SourceMessageID string `json:"sourceMessageId"`
	}

	msg, err := a2ui.Decode[extensions]([]byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "checkout.submit",
	    "surfaceId": "checkout",
	    "sourceComponentId": "submit",
	    "actionId": "onSubmit",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {},
	    "sourceMessageId":"msg_123"
	  }
	}`))
	if err != nil {
		t.Fatal(err)
	}

	action, ok := msg.Action()
	if !ok {
		t.Fatalf("got %s, want action", msg.Kind())
	}
	if action.Extensions.ActionID != "onSubmit" || action.Extensions.SourceMessageID != "msg_123" {
		t.Fatalf("extensions = %#v", action.Extensions)
	}
}

func TestDecodeWithDefaultExtensionsPreservesExtensions(t *testing.T) {
	msg, err := a2ui.Decode[a2ui.Extensions]([]byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "checkout.submit",
	    "surfaceId": "checkout",
	    "sourceComponentId": "submit",
	    "actionId": "onSubmit",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {},
	    "sourceMessageId":"msg_123"
	  }
	}`))
	if err != nil {
		t.Fatal(err)
	}

	action, ok := msg.Action()
	if !ok {
		t.Fatalf("got %s, want action", msg.Kind())
	}
	if string(action.Extensions["actionId"]) != `"onSubmit"` ||
		string(action.Extensions["sourceMessageId"]) != `"msg_123"` {
		t.Fatalf("extensions = %#v", action.Extensions)
	}
}

func TestDecodeWithNoExtensionsAcceptsAndIgnoresExtensions(t *testing.T) {
	msg, err := a2ui.NewDecoder[a2ui.NoExtensions]().Decode([]byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "checkout.submit",
	    "surfaceId": "checkout",
	    "sourceComponentId": "submit",
	    "actionId": "onSubmit",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {},
	    "sourceMessageId":"msg_123"
	  }
	}`))
	if err != nil {
		t.Fatal(err)
	}

	action, ok := msg.Action()
	if !ok {
		t.Fatalf("got %s, want action", msg.Kind())
	}
	if action.Extensions != (a2ui.NoExtensions{}) {
		t.Fatalf("extensions = %#v", action.Extensions)
	}
}

func TestDecodeWithTypedExtensionsRejectsUnknownExtensionField(t *testing.T) {
	type extensions struct {
		SourceMessageID string `json:"sourceMessageId"`
	}

	_, err := a2ui.Decode[extensions]([]byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "checkout.submit",
	    "surfaceId": "checkout",
	    "sourceComponentId": "submit",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {},
	    "sourceMessageId":"msg_123",
	    "unexpected":"x"
	  }
	}`))
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("err = %v", err)
	}
}

func TestDecodeRejectsV09ByDefault(t *testing.T) {
	_, err := a2ui.Decode[a2ui.Extensions]([]byte(`{
	  "version": "v0.9",
		  "action": {
		    "name": "save",
		    "surfaceId": "main",
		    "sourceComponentId": "save",
		    "timestamp": "2026-09-04T11:20:00Z",
		    "context": {}
		  }
	}`))
	if !errors.Is(err, a2ui.ErrUnsupportedVersion) {
		t.Fatalf("err = %v", err)
	}
}

func TestDecoderCanAcceptV09(t *testing.T) {
	d := a2ui.NewDecoder[a2ui.Extensions](a2ui.WithAcceptedVersions(a2ui.Version09, a2ui.Version091))

	msg, err := d.Decode([]byte(`{
	  "version": "v0.9",
		  "action": {
		    "name": "save",
		    "surfaceId": "main",
		    "sourceComponentId": "save",
		    "timestamp": "2026-09-04T11:20:00Z",
		    "context": {}
		  }
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if msg.Version() != "v0.9" {
		t.Fatalf("version = %q", msg.Version())
	}
}

func TestInvalidMessageFailsSchemaValidation(t *testing.T) {
	_, err := a2ui.Decode[a2ui.Extensions]([]byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "save"
	  }
	}`))
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("err = %v", err)
	}
}

func TestDecodeReaderRejectsMessageTooLarge(t *testing.T) {
	decoder := a2ui.NewDecoder[a2ui.Extensions](a2ui.WithMaxMessageBytes(8))

	_, err := decoder.DecodeReader(strings.NewReader(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "save",
	    "surfaceId": "main",
	    "sourceComponentId": "save",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {}
	  }
	}`))
	if !errors.Is(err, a2ui.ErrMessageTooLarge) {
		t.Fatalf("err = %v, want ErrMessageTooLarge", err)
	}
}

func TestDecodeList(t *testing.T) {
	decoder := a2ui.NewDecoder[a2ui.Extensions](
		a2ui.WithAcceptedVersions(a2ui.Version091, a2ui.Version09),
	)

	msgs, err := decoder.DecodeList([]byte(`[
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "checkout.submit",
	      "surfaceId": "checkout",
	      "sourceComponentId": "submit",
	      "timestamp": "2026-09-04T11:20:00Z",
	      "context": {}
	    }
	  },
	  {
	    "version": "v0.9",
	    "error": {
	      "code": "RENDER_FAILED",
	      "surfaceId": "checkout",
	      "message": "renderer failed"
	    }
	  }
	]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 2 {
		t.Fatalf("len = %d, want 2", len(msgs))
	}
	if msgs[0].Kind() != a2ui.KindAction {
		t.Fatalf("msgs[0].Kind() = %s, want action", msgs[0].Kind())
	}
	if msgs[1].Kind() != a2ui.KindError {
		t.Fatalf("msgs[1].Kind() = %s, want error", msgs[1].Kind())
	}
	if msgs[1].Version() != a2ui.Version09 {
		t.Fatalf("msgs[1].Version() = %q, want %q", msgs[1].Version(), a2ui.Version09)
	}
}

func TestDecodeListAllowsEmptyList(t *testing.T) {
	msgs, err := a2ui.DecodeList[a2ui.Extensions]([]byte(`[]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 0 {
		t.Fatalf("len = %d, want 0", len(msgs))
	}
}

func TestDecodeListRejectsInvalidMessage(t *testing.T) {
	_, err := a2ui.DecodeList[a2ui.Extensions]([]byte(`[
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "checkout.submit"
	    }
	  }
	]`))
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("err = %v, want ErrInvalidMessage", err)
	}
}

func TestDecodeListPrefixesValidationPath(t *testing.T) {
	_, err := a2ui.DecodeList[a2ui.Extensions]([]byte(`[
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "checkout.submit",
	      "surfaceId": "checkout",
	      "sourceComponentId": "submit",
	      "timestamp": "2026-09-04T11:20:00Z",
	      "context": {}
	    }
	  },
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "checkout.submit"
	    }
	  }
	]`))

	assertValidationPath(t, err, "/1/action")
}

func TestDecodeListRejectsTooManyMessages(t *testing.T) {
	decoder := a2ui.NewDecoder[a2ui.Extensions](a2ui.WithMaxMessages(1))

	_, err := decoder.DecodeList([]byte(`[
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "checkout.submit",
	      "surfaceId": "checkout",
	      "sourceComponentId": "submit",
	      "timestamp": "2026-09-04T11:20:00Z",
	      "context": {}
	    }
	  },
	  {
	    "version": "v0.9.1",
	    "action": {
	      "name": "checkout.cancel",
	      "surfaceId": "checkout",
	      "sourceComponentId": "cancel",
	      "timestamp": "2026-09-04T11:20:01Z",
	      "context": {}
	    }
	  }
	]`))
	if !errors.Is(err, a2ui.ErrTooManyMessages) {
		t.Fatalf("err = %v, want ErrTooManyMessages", err)
	}
}

func TestDecodeListReader(t *testing.T) {
	decoder := a2ui.NewDecoder[a2ui.Extensions](a2ui.WithMaxMessageBytes(1024))

	msgs, err := decoder.DecodeListReader(strings.NewReader(`[
	  {
	    "version": "v0.9.1",
	    "error": {
	      "code": "RENDER_FAILED",
	      "surfaceId": "checkout",
	      "message": "renderer failed"
	    }
	  }
	]`))
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 || msgs[0].Kind() != a2ui.KindError {
		t.Fatalf("messages = %#v", msgs)
	}
}

func TestDecodeListReaderRejectsMessageTooLarge(t *testing.T) {
	decoder := a2ui.NewDecoder[a2ui.Extensions](a2ui.WithMaxMessageBytes(8))

	_, err := decoder.DecodeListReader(strings.NewReader(`[]` + strings.Repeat(" ", 8)))
	if !errors.Is(err, a2ui.ErrMessageTooLarge) {
		t.Fatalf("err = %v, want ErrMessageTooLarge", err)
	}
}

func TestDecodeWrapper(t *testing.T) {
	msgs, err := a2ui.DecodeWrapper[a2ui.Extensions]([]byte(`{
	  "messages": [
	    {
	      "version": "v0.9.1",
	      "action": {
	        "name": "checkout.submit",
	        "surfaceId": "checkout",
	        "sourceComponentId": "submit",
	        "timestamp": "2026-09-04T11:20:00Z",
	        "context": {}
	      }
	    }
	  ]
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 1 {
		t.Fatalf("len = %d, want 1", len(msgs))
	}
	if msgs[0].Kind() != a2ui.KindAction {
		t.Fatalf("msgs[0].Kind() = %s, want action", msgs[0].Kind())
	}
}

func TestDecodeWrapperRejectsExtraProperty(t *testing.T) {
	_, err := a2ui.DecodeWrapper[a2ui.Extensions]([]byte(`{
	  "messages": [],
	  "traceId": "tr_123"
	}`))
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("err = %v, want ErrInvalidMessage", err)
	}
}

func TestDecodeWrapperPrefixesValidationPath(t *testing.T) {
	_, err := a2ui.DecodeWrapper[a2ui.Extensions]([]byte(`{
	  "messages": [
	    {
	      "version": "v0.9.1",
	      "action": {
	        "name": "checkout.submit"
	      }
	    }
	  ]
	}`))

	assertValidationPath(t, err, "/messages/0/action")
}

func TestDecodeWrapperPrefixesMessagesValidationPath(t *testing.T) {
	_, err := a2ui.DecodeWrapper[a2ui.Extensions]([]byte(`{
	  "messages": {}
	}`))

	assertValidationPath(t, err, "/messages")
}

func TestDecodeWrapperReader(t *testing.T) {
	msgs, err := a2ui.DecodeWrapperReader[a2ui.Extensions](strings.NewReader(`{
	  "messages": []
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(msgs) != 0 {
		t.Fatalf("len = %d, want 0", len(msgs))
	}
}

func assertValidationPath(t *testing.T, err error, want string) {
	t.Helper()
	if !errors.Is(err, a2ui.ErrInvalidMessage) {
		t.Fatalf("err = %v, want ErrInvalidMessage", err)
	}
	var validationErr *a2ui.ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("err = %T, want ValidationError", err)
	}
	if validationErr.Path != want {
		t.Fatalf("ValidationError.Path = %q, want %q", validationErr.Path, want)
	}
}
