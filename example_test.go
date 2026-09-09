package a2ui_test

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/satorunooshie/a2ui-go"
)

func ExampleDecode() {
	msg, err := a2ui.Decode[a2ui.Extensions]([]byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "checkout.submit",
	    "surfaceId": "checkout",
	    "sourceComponentId": "submit-button",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {"orderId":"ord_123","confirm":true}
	  }
	}`))
	if err != nil {
		fmt.Println(err)
		return
	}

	action, ok := msg.Action()
	if !ok {
		fmt.Println("not an action")
		return
	}
	var input struct {
		OrderID string `json:"orderId"`
		Confirm bool   `json:"confirm"`
	}
	if err := action.Context.Decode(&input); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("%s %s %s %t\n", action.Kind(), action.Name, input.OrderID, input.Confirm)

	// Output:
	// action checkout.submit ord_123 true
}

func ExampleMux_HandleTypedFunc() {
	type appExtensions struct {
		ActionID string `json:"actionId"`
	}
	type selectContext struct {
		PlaceID string `json:"placeId"`
	}

	mux := a2ui.NewMux[appExtensions]()
	err := mux.HandleTypedFunc("place.select", func(ctx context.Context, action a2ui.TypedAction[selectContext, appExtensions]) error {
		fmt.Printf(
			"place=%s surface=%s action=%s\n",
			action.Context.PlaceID,
			action.SurfaceID,
			action.Extensions.ActionID,
		)
		return nil
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	processor, err := a2ui.NewProcessor(mux)
	if err != nil {
		fmt.Println(err)
		return
	}

	err = processor.Process(context.Background(), []byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "place.select",
	    "surfaceId": "recommendations",
	    "sourceComponentId": "choice-ippudo",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {"placeId":"ippudo-ginza"},
	    "actionId": "onSelect"
	  }
	}`))
	if err != nil {
		fmt.Println(err)
		return
	}

	// Output:
	// place=ippudo-ginza surface=recommendations action=onSelect
}

func ExampleProcessor_ProcessReader() {
	handler := a2ui.HandlerFunc[a2ui.Extensions](func(ctx context.Context, msg a2ui.Message[a2ui.Extensions]) error {
		fmt.Println(msg.Kind())
		return nil
	})

	processor, err := a2ui.NewProcessor(handler, a2ui.WithMaxMessageBytes(1024))
	if err != nil {
		fmt.Println(err)
		return
	}

	err = processor.ProcessReader(context.Background(), strings.NewReader(`{
	  "version": "v0.9.1",
	  "error": {
	    "code": "RENDER_FAILED",
	    "surfaceId": "recommendations",
	    "message": "failed to resolve component data"
	  }
	}`))
	if err != nil {
		fmt.Println(err)
		return
	}

	// Output:
	// error
}

func ExampleCatalogRegistry_ValidateOutbound() {
	catalogs := a2ui.NewCatalogRegistry()
	catalogID, err := catalogs.RegisterCatalog(exampleCatalogJSON())
	if err != nil {
		fmt.Println(err)
		return
	}

	payload := []byte(`{
	  "version": "v0.9.1",
	  "updateComponents": {
	    "surfaceId": "recommendations",
	    "components": [
	      {
	        "id": "choice-ippudo",
	        "component": "Button",
	        "label": "Ippudo Ginza",
	        "action": {
	          "event": {
	            "name": "place.select",
	            "context": {
	              "placeId": {"path": "/selectedPlaceId"}
	            }
	          }
	        }
	      }
	    ]
	  }
	}`)

	if err := catalogs.ValidateOutbound(catalogID, payload); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("outbound valid")

	// Output:
	// outbound valid
}

func ExampleInboundValidator_ValidateAction() {
	catalogs := a2ui.NewCatalogRegistry()
	catalogID, err := catalogs.RegisterCatalog(exampleCatalogJSON())
	if err != nil {
		fmt.Println(err)
		return
	}

	validator, err := a2ui.NewInboundValidator(catalogs)
	if err != nil {
		fmt.Println(err)
		return
	}

	snapshot := a2ui.SurfaceSnapshot{
		SurfaceID: "recommendations",
		CatalogID: catalogID,
		Components: []json.RawMessage{
			json.RawMessage(`{
			  "id": "choice-ippudo",
			  "component": "Button",
			  "label": "Ippudo Ginza",
			  "action": {
			    "event": {
			      "name": "place.select",
			      "context": {
			        "placeId": {"path": "/selectedPlaceId"}
			      }
			    }
			  }
			}`),
		},
	}

	msg, err := a2ui.Decode[a2ui.NoExtensions]([]byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "place.select",
	    "surfaceId": "recommendations",
	    "sourceComponentId": "choice-ippudo",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {"placeId":"ippudo-ginza"}
	  }
	}`))
	if err != nil {
		fmt.Println(err)
		return
	}

	action, ok := msg.Action()
	if !ok {
		fmt.Println("not an action")
		return
	}
	if err := validator.ValidateAction(snapshot, a2ui.InboundActionFrom(action)); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("inbound valid")

	// Output:
	// inbound valid
}

func ExampleValidateClientCapabilities() {
	err := a2ui.ValidateClientCapabilities([]byte(`{
	  "v0.9": {
	    "supportedCatalogIds": [
	      "https://example.com/catalogs/recommendations/v1/catalog.json"
	    ]
	  }
	}`))
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("capabilities valid")

	// Output:
	// capabilities valid
}

func exampleCatalogJSON() []byte {
	return []byte(`{
	  "catalogId": "https://example.com/catalogs/recommendations/v1/catalog.json",
	  "components": {
	    "Button": {
	      "type": "object",
	      "properties": {
	        "id": {"type": "string"},
	        "component": {"const": "Button"},
	        "label": {"type": "string"},
	        "action": {
	          "type": "object",
	          "properties": {
	            "event": {
	              "type": "object",
	              "properties": {
	                "name": {"type": "string"},
	                "context": {
	                  "type": "object",
	                  "additionalProperties": true
	                }
	              },
	              "required": ["name"],
	              "additionalProperties": false
	            }
	          },
	          "required": ["event"],
	          "additionalProperties": false
	        }
	      },
	      "required": ["id", "component", "label", "action"],
	      "additionalProperties": false
	    }
	  },
	  "theme": {
	    "primaryColor": {"type": "string"}
	  }
	}`)
}
