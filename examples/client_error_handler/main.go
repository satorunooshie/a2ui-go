package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/satorunooshie/a2ui-go"
)

func main() {
	mux := a2ui.NewMux[a2ui.Extensions]()

	if err := mux.HandleErrorFunc(func(ctx context.Context, clientErr a2ui.ClientError[a2ui.Extensions]) error {
		fmt.Printf(
			"client error code=%s surface=%s message=%q\n",
			clientErr.Code,
			clientErr.SurfaceID,
			clientErr.Message,
		)

		var renderer string
		if raw := clientErr.Extra["renderer"]; raw != nil {
			if err := json.Unmarshal(raw, &renderer); err != nil {
				return err
			}
			fmt.Printf("renderer=%s\n", renderer)
		}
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
	  "error": {
	    "code": "RENDER_FAILED",
	    "surfaceId": "recommendations",
	    "message": "failed to resolve component data",
	    "renderer": "ios",
	    "retryable": true
	  }
	}`)

	if err := processor.Process(context.Background(), payload); err != nil {
		log.Fatal(err)
	}
}
