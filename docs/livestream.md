
# Hawk LiveStream


Hawk's LiveStream feature provides Server-Sent Events (SSE) for
sending real-time updates from the server to a connected HTTP client.

It is a general-purpose HTTP streaming feature. It is not limited to the
queue system: an application can use it for job progress, notifications,
status updates, dashboards, or any other data that the server needs to
push to a client over an HTTP connection.
1. What LiveStream does
With a normal HTTP response, the server typically sends a response and
finishes the request. With SSE, the server keeps the response connection
open and can write multiple events over time.

The flow is:
1. The client makes an HTTP request to a Hawk route.
2. Hawk verifies that the response writer supports flushing.
3. Hawk configures the response as an SSE stream.
4. The route callback receives a *hawk.Stream.
5. The callback sends named events with stream.Event(...).
6. Hawk flushes each event so the client can receive it without waiting
   for the handler to finish.
7. The stream ends when the callback returns, the request context is
   cancelled, or the connection is otherwise closed.
SSE is one-way: the server sends events to the client. The client
does not send messages back through the SSE stream. Use a separate HTTP
request or another communication mechanism for client-to-server actions.
2. Registering a LiveStream route
Use Context.LiveStream inside a route handler:

```go
router.GET("/events", func(c *hawk.Context) {
    err := c.LiveStream(func(stream *hawk.Stream) error {
        // Send events here.
        return nil
    })

    if err != nil {
        // Handle an error only if the stream was not successfully started.
        log.Println("livestream error:", err)
    }
})
```
The callback receives a *hawk.Stream. Use that value to write events
and to observe when the client disconnects.
Once streaming has started, do not try to send a second normal HTTP
response (for example, c.JSON(...) or another WriteHeader). The
response is already an SSE response. Doing so can cause errors such as
superfluous response.WriteHeader.

3. Sending events
The main method for publishing data is:
stream.Event(name string, data any) error
Example:

```go
type Progress struct {
    Current int    `json:"current"`
    Total   int    `json:"total"`
    Status  string `json:"status"`
}

err := stream.Event("progress", Progress{
    Current: 3,
    Total:   10,
    Status:  "running",
})
if err != nil {
    return err
}
```
Hawk JSON-encodes the supplied data and writes an SSE message in this
format:
event: progress
```go
data: {"current":3,"total":10,"status":"running"}
```
The blank line at the end is important: it marks the end of an SSE
event.

The event name is used by the browser to identify the event type. Use a
non-empty event name and do not include newline characters in it. The
data can be any value supported by Go's encoding/json.

Each event is flushed after it is written. This allows the client to
receive events while the handler is still running.
4. Detecting client disconnects
Use RequestContext() to access the HTTP request context:
```go
select {
case <-stream.RequestContext().Done():
    return nil
default:
    // The request is still active.
}
```
For a long-running loop, check the context on every iteration:
func streamUpdates(stream *hawk.Stream) error {
    ticker := time.NewTicker(time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-stream.RequestContext().Done():
            return nil

        case <-ticker.C:
            if err := stream.Event("heartbeat", map[string]string{
                "status": "connected",
            }); err != nil {
                return err
            }
        }
    }
}
The request context is cancelled when the client disconnects or the
request is otherwise cancelled. A streaming loop should observe it so
that it does not continue doing unnecessary work after the client is
gone.
5. Complete example: periodic updates
```go
router.GET("/live", func(c *hawk.Context) {
    err := c.LiveStream(func(stream *hawk.Stream) error {
        ticker := time.NewTicker(time.Second)
        defer ticker.Stop()

        for i := 0; i < 6; i++ {
            select {
            case <-stream.RequestContext().Done():
                return nil

            case <-ticker.C:
                log.Println("Sending:", i)

                if err := stream.Event("message", map[string]int{
                    "count": i,
                }); err != nil {
                    return err
                }
            }
        }

        return nil
    })

    if err != nil {
        log.Println("livestream error:", err)
    }
})
```
This example sends six message events, one per second, and then
returns from the callback. Returning ends that server-side stream.
6. Consuming events in a browser
The browser's EventSource API can connect to the route:
```js
const source = new EventSource("/live");

source.addEventListener("message", (event) => {
    const data = JSON.parse(event.data);
    console.log("Received:", data);
});

source.onerror = (error) => {
    console.log("EventSource connection state:", source.readyState);
};
```
For a custom event name such as progress, listen for that exact name:
```js
const source = new EventSource("/events");

source.addEventListener("progress", (event) => {
    const progress = JSON.parse(event.data);
    console.log(progress.current, progress.total, progress.status);
});
```
When the client no longer needs the stream, close it:
```js 
source.close();
``` 
Important: EventSource reconnects automatically
A finite server handler can send all its events and return, but the
browser's EventSource normally attempts to reconnect when the
connection closes. This can make the server appear to receive repeated
requests after a finite stream has completed.

If the client knows that the stream is finished, close its
EventSource:
source.addEventListener("complete", (event) => {
    console.log("Stream completed:", event.data);
    source.close();
});
The server can send that final event before returning:
```go
if err := stream.Event("complete", map[string]string{
    "status": "finished",
}); err != nil {
    return err
}

return nil
```
