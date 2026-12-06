package queue

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

type worker struct {
	queue string
    amount int
}

func NewWorker(queue string, workerNums int) *worker {
	return &worker{
		queue: queue,
		amount: workerNums,
	}
}

func (w *worker) Run() {
    if w.amount <= 0 {
        w.amount = 1
    }
    fmt.Println("number of workers", w.queue)
    var wg sync.WaitGroup

    for i := 1; i <= w.amount; i++ {
        wg.Add(1)
        go func(workerIndex int) {

            defer wg.Done()
            for {
                message, err := Queue.driver.Pop(w.queue)
                if err != nil {
                    time.Sleep(time.Second)
                    continue
                }

                if message == nil {
                    // Avoid continuously querying an empty queue.
                    time.Sleep(time.Second)
                    continue
                }
                fmt.Println("picked by worker", i, " to processing ", message.ID)
                w.process(*message)
                // Queue.driver.Recovery()
            }
        }(i)
    }

    wg.Wait()
}

func (w *worker) process(message Message) {
    factory := GetJob(message.Job)
    if factory == nil {
        Queue.driver.Dead(message)
    }

    job := factory()

    if err := json.Unmarshal(message.Payload, job); err != nil {
        fmt.Println("err:",err)
        Queue.driver.Dead(message)
        return
    }

    handle := *job
    if err := handle.Handle(); err != nil {
        if message.Attempt >= 3 {
            if err := Queue.driver.Dead(message); err != nil{
                fmt.Println("err:", err.Error())
            }
            return
        }

        if err := Queue.driver.RePush(message); err != nil{
            fmt.Println("err:", err.Error())
        }
        return
    }

    if err := Queue.driver.Completed(message); err != nil{
        fmt.Println("err:", err.Error())
    }
    
}
// This is an example of polymorphism through Go interfaces: