package a2ui_test

import (
	"testing"

	"github.com/satorunooshie/a2ui-go"
)

func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "save",
	    "surfaceId": "main",
	    "sourceComponentId": "save-button",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {}
	  }
	}`))
	f.Add([]byte(`{
	  "version": "v0.9.1",
	  "error": {
	    "code": "RENDER_FAILED",
	    "surfaceId": "main",
	    "message": "renderer failed"
	  }
	}`))
	f.Add([]byte(`not json`))

	f.Fuzz(func(t *testing.T, payload []byte) {
		if len(payload) > 1<<20 {
			t.Skip()
		}
		_, _ = a2ui.Decode[a2ui.Extensions](payload)
	})
}

func FuzzDecodeList(f *testing.F) {
	f.Add([]byte(`[]`))
	f.Add([]byte(`[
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
	f.Add([]byte(`not json`))

	f.Fuzz(func(t *testing.T, payload []byte) {
		if len(payload) > 1<<20 {
			t.Skip()
		}
		decoder := a2ui.NewDecoder[a2ui.Extensions](a2ui.WithMaxMessages(64))
		_, _ = decoder.DecodeList(payload)
	})
}

func FuzzDecodeWrapper(f *testing.F) {
	f.Add([]byte(`{"messages":[]}`))
	f.Add([]byte(`{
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
	f.Add([]byte(`not json`))

	f.Fuzz(func(t *testing.T, payload []byte) {
		if len(payload) > 1<<20 {
			t.Skip()
		}
		decoder := a2ui.NewDecoder[a2ui.Extensions](a2ui.WithMaxMessages(64))
		_, _ = decoder.DecodeWrapper(payload)
	})
}

func FuzzDecodeClientDataModel(f *testing.F) {
	f.Add([]byte(`{
	  "version": "v0.9.1",
	  "surfaces": {
	    "main": {}
	  }
	}`))
	f.Add([]byte(`{
	  "version": "v0.9.1",
	  "surfaces": {}
	}`))
	f.Add([]byte(`not json`))

	f.Fuzz(func(t *testing.T, payload []byte) {
		if len(payload) > 1<<20 {
			t.Skip()
		}
		_, _ = a2ui.DecodeClientDataModel(payload)
	})
}
