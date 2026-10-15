package queue

import (
	"encoding/json"
	"fmt"

	"github.com/beyond3800/hawk/redis"
)

type RedisDriver struct{}

func (r RedisDriver) Push(message Message) error {
	key := "queue:" + message.Queue
	data, err := json.Marshal(message)
	if err != nil{
		return fmt.Errorf("Unable to marshal data")
	}
	err = redis.Set(key,data)
	if err != nil{
		return fmt.Errorf("Redis error")
	}
	fmt.Println("Push to redis succesfully")
	return nil
}
func (r RedisDriver) RePush(message Message) error {
	message.Statue = string(StatusPending)
	message.Attempt++
	r.Push(message)
	return nil
}

func (r RedisDriver) Pop(queue string) (*Message, error) {
	key := "queue:" + queue
	data, err := redis.Get(key)
	if err != nil{
		return nil, nil
	}
	var message Message
	if err := json.Unmarshal(data, &message); err != nil{
		return nil,err
	}
    r.Processing(message)
	
	return &message, nil
}

func (r RedisDriver) Processing(message Message) error {
	message.Statue = string(StatusProcessing)
	key := "processing:" + message.Queue
	data, err := json.Marshal(message)
	if err != nil{
		return fmt.Errorf("Unable to marshal data")
	}
	err = redis.Set(key,data)
	if err != nil{
		return fmt.Errorf("Redis error")
	}
	return nil
}

func (r RedisDriver) Completed(message Message) error{
	message.Statue = string(StatusCompleted)
	key := "completed-queue:" + message.Queue
	data, err := json.Marshal(message)
	if err != nil{
		return fmt.Errorf("Unable to marshal data")
	}
	err = redis.Set(key,data)
	if err != nil{
		return fmt.Errorf("Redis error")
	}
	// Removing the completed work out of processing
	processingkey := fmt.Sprintf("processing:%v",message.Queue)
	err = Queue.driver.Delete(message,processingkey)
	if err != nil{
		return err
	}
	r.UpdateBatch(message)
	return nil
}
func (r RedisDriver) Monitoring(batchID string) (JobBatch,error){

	return JobBatch{},nil
}
func (r RedisDriver) UpdateBatch(message Message) error {
	key := "job_disatches"+message.BatchID
	data, err := redis.Get(key)
	var jobBatch JobBatch
	err = json.Unmarshal(data, &jobBatch)
	if err != nil{
		return err
	}
	if message.Statue == string(StatusCompleted){
		jobBatch.SuccessfulJobs++
	}
	if message.Statue == string(StatusDead){
		jobBatch.FailedJobs++
	}

	newJobBatch,err := json.Marshal(jobBatch)
	if err != nil{
		return err
	}
	err = redis.Set(key, newJobBatch)
	return err
}
func (r RedisDriver) Dead(message Message) error{
	message.Statue = string(StatusDead)
	key := "Dead-queue:" + message.Queue
	data, err := json.Marshal(message)
	if err != nil{
		return fmt.Errorf("Unable to marshal data")
	}
	err = redis.Set(key,data)
	if err != nil{
		return fmt.Errorf("Redis error")
	}
	r.UpdateBatch(message)
	return nil
}
func (r RedisDriver) Delete(message Message, key string) error {
	data, err := json.Marshal(message)
	if err != nil{
		return fmt.Errorf("Unable to marshal data")
	}
	err = redis.Delete(key, data)
	return nil
}
func (r RedisDriver) SaveBatch(numOfJob int, batchID string) error {
	key := "job_dispatches"+batchID
	jobDispatch := JobBatch{
		ID: batchID,
		JobsDispatched: numOfJob,
		SuccessfulJobs: 0,
		FailedJobs: 0,
		IsLive: true,
	}
	data, err := json.Marshal(jobDispatch)
	if err != nil{
		fmt.Println(err)
		return err
	}
	err = redis.Set(key,data)
	if err != nil{
		return fmt.Errorf("Redis error")
	}
	return nil
}

func (r RedisDriver) DeleteBatch(batchID string) error{
	
	return nil
}
func (r RedisDriver) Clear() error{
	return nil
}