package queue

import (
	"fmt"
	"sync"
)

func StartWork(){
	err := Queue.driver.Recovery()
	if err != nil {
		fmt.Println(err)
	}
	var wg sync.WaitGroup
	// each queue takes a worker
	for _, queue := range QueueRegistered {
		wg.Add(1)
		go func(queueName string){
			defer wg.Done()
			workerNum := QueueWorkerNum[queueName]
			worker := NewWorker(queueName, workerNum)
			worker.Run()
		}(queue)
	}
	wg.Wait()
}