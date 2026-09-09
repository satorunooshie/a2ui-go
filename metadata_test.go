package a2ui_test

import (
	"errors"
	"testing"

	"github.com/satorunooshie/a2ui-go"
)

func TestDecodeClientDataModel(t *testing.T) {
	model, err := a2ui.DecodeClientDataModel([]byte(`{
	  "version": "v0.9",
	  "surfaces": {
	    "checkout": {
	      "orderId": "ord_123",
	      "confirm": true
	    }
	  }
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if model.Version != a2ui.Version09 {
		t.Fatalf("Version = %q, want %q", model.Version, a2ui.Version09)
	}

	var surface struct {
		OrderID string `json:"orderId"`
		Confirm bool   `json:"confirm"`
	}
	if err := model.DecodeSurface("checkout", &surface); err != nil {
		t.Fatal(err)
	}
	if surface.OrderID != "ord_123" || !surface.Confirm {
		t.Fatalf("surface = %#v", surface)
	}
}

func TestDecodeClientDataModelAcceptsV091(t *testing.T) {
	model, err := a2ui.DecodeClientDataModel([]byte(`{
	  "version": "v0.9.1",
	  "surfaces": {
	    "checkout": {}
	  }
	}`))
	if err != nil {
		t.Fatal(err)
	}
	if model.Version != a2ui.Version091 {
		t.Fatalf("Version = %q, want %q", model.Version, a2ui.Version091)
	}
}

func TestDecodeClientDataModelRejectsSchemaInvalidPayloads(t *testing.T) {
	tests := []struct {
		name    string
		payload string
	}{
		{
			name: "missing version",
			payload: `{
			  "surfaces": {}
			}`,
		},
		{
			name: "unsupported version",
			payload: `{
			  "version": "v1.0",
			  "surfaces": {}
			}`,
		},
		{
			name: "extra top-level property",
			payload: `{
			  "version": "v0.9.1",
			  "surfaces": {},
			  "traceId": "tr_123"
			}`,
		},
		{
			name: "surfaces is array",
			payload: `{
			  "version": "v0.9.1",
			  "surfaces": []
			}`,
		},
		{
			name: "surface value is array",
			payload: `{
			  "version": "v0.9.1",
			  "surfaces": {
			    "checkout": []
			  }
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := a2ui.DecodeClientDataModel([]byte(tt.payload))
			if !errors.Is(err, a2ui.ErrInvalidMessage) {
				t.Fatalf("err = %v, want ErrInvalidMessage", err)
			}
		})
	}
}
