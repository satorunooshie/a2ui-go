package main

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/satorunooshie/a2ui-go"
)

func main() {
	msg, err := a2ui.Decode[a2ui.Extensions]([]byte(`{
	  "version": "v0.9.1",
	  "action": {
	    "name": "place.select",
	    "surfaceId": "recommendations",
	    "sourceComponentId": "choice-ippudo",
	    "timestamp": "2026-09-04T11:20:00Z",
	    "context": {
	      "placeId": "ippudo-ginza"
	    },
	    "actionId": "onSelect",
	    "sourceMessageId": "msg_123",
	    "experimentArm": "ranking-b"
	  }
	}`))
	if err != nil {
		log.Fatal(err)
	}

	action, ok := msg.Action()
	if !ok {
		log.Fatalf("got %s, want action", msg.Kind())
	}

	actionID, err := stringExtension(action.Extensions, "actionId")
	if err != nil {
		log.Fatal(err)
	}
	sourceMessageID, err := stringExtension(action.Extensions, "sourceMessageId")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf(
		"action=%s surface=%s component=%s actionId=%s message=%s extensions=%d\n",
		action.Name,
		action.SurfaceID,
		action.SourceComponentID,
		actionID,
		sourceMessageID,
		len(action.Extensions),
	)
}

func stringExtension(extensions a2ui.Extensions, key string) (string, error) {
	raw, ok := extensions[key]
	if !ok {
		return "", fmt.Errorf("missing extension %q", key)
	}

	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", fmt.Errorf("decode extension %q: %w", key, err)
	}
	return value, nil
}
