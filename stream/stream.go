package stream

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
)

type Stream struct {
	Writer    http.ResponseWriter
	Request  *http.Request
	Mu       sync.Mutex
	Flusher  http.Flusher
}

func (s *Stream) RequestContext() context.Context{
	return s.Request.Context()
}
func (s *Stream) Event(name string, data any) error {
    payload, err := json.Marshal(data)
    if err != nil {
        return err
    }

    s.Mu.Lock()
    defer s.Mu.Unlock()

    if _, err := fmt.Fprintf(
        s.Writer,
        "event: %s\ndata: %s\n\n",
        name,
        payload,
    ); err != nil {
        return err
    }

    s.Flusher.Flush()
    return nil
}