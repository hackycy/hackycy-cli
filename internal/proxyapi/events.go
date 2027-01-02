package proxyapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/hackycy/hackycy-cli/internal/proxystate"
)

// streamEvents serves the global and environment SSE endpoints. The stream
// carries only notifications; every state change is still authorized and
// audited by the ordinary HTTP handlers.
func (h *sessionHandler) streamEvents(w http.ResponseWriter, r *http.Request, req proxystate.Request, action, target string) {
	environmentID := ""
	if action == "environment_events" {
		environmentID = target
	}
	sub, err := h.state.Subscribe(req, environmentID, action)
	if err != nil {
		sessionError(w, req.ID, err)
		return
	}
	defer sub.Close()
	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	controller := http.NewResponseController(w)
	if controller.Flush() != nil {
		return
	}
	for {
		event, ok := sub.Next(r.Context())
		if !ok {
			return
		}
		if err = writeEvent(w, event); err != nil {
			return
		}
		if controller.Flush() != nil {
			return
		}
	}
}

func writeEvent(w io.Writer, event proxystate.Event) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(w, "id: %s\nevent: %s\ndata: %s\n\n", event.EventID, event.Type, data)
	return err
}
