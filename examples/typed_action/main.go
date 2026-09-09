package main

import (
	"context"
	"fmt"
	"log"

	"github.com/satorunooshie/a2ui-go"
)

type AppExtensions struct {
	ActionID        string `json:"actionId"`
	SourceMessageID string `json:"sourceMessageId"`
}

type SubmitContext struct {
	OrderID string `json:"orderId"`
	Confirm bool   `json:"confirm"`
}

func main() {
	mux := a2ui.NewMux[AppExtensions]()

	if err := mux.HandleTypedFunc("checkout.submit", func(ctx context.Context, action a2ui.TypedAction[SubmitContext, AppExtensions]) error {
		fmt.Printf(
			"submit order=%s confirm=%t surface=%s component=%s action=%s message=%s\n",
			action.Context.OrderID,
			action.Context.Confirm,
			action.SurfaceID,
			action.SourceComponentID,
			action.Extensions.ActionID,
			action.Extensions.SourceMessageID,
		)
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	if err := mux.HandleErrorFunc(func(ctx context.Context, clientErr a2ui.ClientError[AppExtensions]) error {
		log.Printf("renderer reported: %v", clientErr)
		return nil
	}); err != nil {
		log.Fatal(err)
	}

	processor, err := a2ui.NewProcessor(mux)
	if err != nil {
		log.Fatal(err)
	}

	payload := []byte(`{
	  "version": "v0.9.1",
	  "action": {
		    "name": "checkout.submit",
		    "surfaceId": "checkout",
		    "sourceComponentId": "submit-button",
		    "actionId": "onSubmit",
		    "timestamp": "2026-09-04T11:20:00Z",
		    "context": {
		      "orderId": "ord_123",
		      "confirm": true
		    },
		    "sourceMessageId": "msg_123"
		  }
		}`)

	if err := processor.Process(context.Background(), payload); err != nil {
		log.Fatal(err)
	}
}
