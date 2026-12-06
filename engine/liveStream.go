package hawk

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/beyond3800/hawk/internal/queue"
	"github.com/beyond3800/hawk/stream"
)

func (c *Context) LiveStream(callback func(stream *stream.Stream) error) error {

	w := c.Response
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	flusher, ok := w.(http.Flusher)
	if !ok{
		http.Error(w,"Streaming is not supported", http.StatusInternalServerError)
		return fmt.Errorf("Streaming is not supported")
	}

	stream := &stream.Stream{
		Writer:w,
		Request: c.Request,
		Flusher: flusher,
	}
	if err := callback(stream); err != nil{
		return fmt.Errorf("SSE error: %v", err.Error())
	}
	return nil

}

func (c *Context) QueuedBatch(){
		c.LiveStream(func(stream *stream.Stream) error {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		id := c.Param("id")		

		var lastPayload string
		for{
			select{
			case <-stream.RequestContext().Done():
				return nil
			case <-ticker.C:
				jobBatch,err := queue.Queue.MonitorBatch(id)
				if err != nil{
					return nil
				}
				if jobBatch.ID == ""{
					return nil
				}
				payload, err := json.Marshal(jobBatch)
				if err != nil {
					return nil
				}
				if string(payload) != lastPayload{
					if err := stream.Event("batch", jobBatch); err != nil{
						return err
					}
					lastPayload = string(payload)

					if !jobBatch.IsLive{
						if err := stream.Event("closed", H{"is_live":false}); err != nil{
							return err
						}
					}
				}
				
			}
		}
	})
}
