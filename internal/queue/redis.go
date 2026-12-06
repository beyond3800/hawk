package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/beyond3800/hawk/redis"
)

type RedisDriver struct{}

func (r RedisDriver) Push(message Message) error {
	key := "queue:" + message.Queue
	data, err := json.Marshal(message)
	if err != nil{
		return fmt.Errorf("Unable to marshal data")
	}

	if message.BatchID != "" {
		batchKey := "queue:batch:" + message.BatchID + ":jobs"
		redis.Set(batchKey, message.ID)
	}
	
	err = redis.Set(key,data)
	if err != nil{
		fmt.Println(err.Error())
		return fmt.Errorf("Redis error")
	}
	if err = r.UpdateJob(message); err != nil {
		return fmt.Errorf("Failed to update job: %w", err)
	}
	return nil
}

func (r RedisDriver) RePush(message Message) error {
    message.Statue = string(StatusPending)
    message.StartedAt = time.Time{}
    message.Attempt++

    if err := r.UpdateJob(message); err != nil {
        return fmt.Errorf("failed to update job: %w", err)
    }

    if err := r.Push(message); err != nil {
        return fmt.Errorf("failed to push job: %w", err)
    }

    return nil
}

func (r RedisDriver) Pop(queueKey string) (*Message, error) {
	key := "queue:" + queueKey
	data, err := redis.Get(key)
	if err != nil{
		return nil, nil
	}
	var message Message
	if err := json.Unmarshal(data, &message); err != nil{
		return nil,err
	}
	message.StartedAt =  time.Now()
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
	if err = r.UpdateJob(message); err != nil {
		return fmt.Errorf("Failed to update job: %w", err)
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
	err = r.removeFromProcessing(message)
	if err != nil{
		return err
	}

	if message.BatchID != ""{
		batchKey := "batch:" + message.BatchID
		err := redis.Cache().HIncrBy(context.Background(), batchKey, "successful_jobs",1).Err()
		if err != nil{
			fmt.Println("Redis error", err)
			return fmt.Errorf("Redis error")
		}
		if err := r.updateLive(message); err != nil{
			fmt.Println("Unable to update live", err)
			return err
		}
	}
	if err = r.UpdateJob(message); err != nil {
		return fmt.Errorf("Failed to update job: %w", err)
	}
	fmt.Println("job completed")
	return nil
}
func (r RedisDriver) Monitoring(batchID string) (JobBatch,error){
	key := "batch:"+ batchID
	jobBatch, err := r.GetBatch(key)
	if err != nil{
		return JobBatch{}, fmt.Errorf("Redis error")
	}
	return jobBatch, nil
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
	// Removing the completed work out of processing
	err = r.removeFromProcessing(message)
	if err != nil{
		return err
	}
	if message.BatchID != ""{
		batchKey := "batch:" + message.BatchID
		err := redis.Cache().HIncrBy(context.Background(), batchKey, "failed_jobs",1).Err()
		if err != nil{
			fmt.Println("Redis error", err)
			return fmt.Errorf("Redis error")
		}
		if err := r.updateLive(message); err != nil{
			fmt.Println("Unable to update live", err)
			return err
		}
	}
	if err = r.UpdateJob(message); err != nil {
		return fmt.Errorf("Failed to update job: %w", err)
	}
	return nil
}
func (r RedisDriver) Delete(message Message, key string) error {
	data, err := json.Marshal(message)
	if err != nil{
		return fmt.Errorf("Unable to marshal data")
	}
	err = redis.Delete(key, data)
	if err != nil{
		return fmt.Errorf("Redis error")
	}
	if err := redis.Cache().Del(context.Background(),"jobs:"+message.ID).Err(); err != nil{
		return fmt.Errorf("Failed to delete job: %w", err)
	}
	return nil
}
func (r RedisDriver) SaveBatch(numOfJob int, batchID, queueName string) error {
    key := "batch:" + batchID

    jobDispatch := map[string]any{
        "id":              batchID,
        "jobs_dispatched": numOfJob,
        "successful_jobs": 0,
        "failed_jobs":     0,
        "is_live":         strconv.FormatBool(true),
		"queue_name":      queueName,
    }

    err := redis.Cache().
        HSet(context.Background(), key, jobDispatch).
        Err()

    if err != nil {
        return fmt.Errorf("failed to save batch: %w", err)
    }

    return nil
}

func (r RedisDriver) GetJob(jobID, queue string) (Message, error) {
    var job Message

    data, err := redis.Cache().
        HGet(context.Background(),"jobs:"+queue, jobID).
        Result()

    if err != nil {
        return Message{}, fmt.Errorf("failed to retrieve job: %w", err)
    }

    if err := json.Unmarshal([]byte(data), &job); err != nil {
        return Message{}, fmt.Errorf("failed to unmarshal job: %w", err)
    }

    return job, nil
}
func (r RedisDriver) GetJobs(page, limit int, status JobStatus, queue string) ([]Message, error) {
    if page < 1 {
        page = 1
    }

    if limit < 1 {
        limit = 100
    }

    start := int64((page - 1) * limit)
    stop := start + int64(limit) - 1

    var messages []Message
    var key string

    switch status {
    case StatusPending:
        key = "queue:" + queue
    case StatusProcessing:
        key = "processing:" + queue
    case StatusCompleted:
        key = "completed-queue:" + queue
    case StatusDead:
        key = "dead-queue:" + queue
    default:
        return nil, fmt.Errorf("invalid job status")
    }

    jobs, err := redis.Cache().
        LRange(context.Background(), key, start, stop).
        Result()

    if err != nil {
        return nil, fmt.Errorf("failed to retrieve jobs: %w", err)
    }

    for _, data := range jobs {
        var message Message

        if err := json.Unmarshal([]byte(data), &message); err != nil {
            return nil, fmt.Errorf("unable to unmarshal job: %w", err)
        }

        messages = append(messages, message)
    }
    return messages, nil
}
func (r RedisDriver) GetBatch(key string) (JobBatch, error){
	data, err := redis.Cache().HGetAll(context.Background(), key).Result()
	if err != nil{
		return JobBatch{}, fmt.Errorf("Redis error at get batch")
	}
	var jobBatch JobBatch

	id := string(data["id"])
	jobBatch.ID = id
	err = json.Unmarshal([]byte(data["jobs_dispatched"]), &jobBatch.JobsDispatched)
	if err != nil{
		return JobBatch{}, fmt.Errorf("Unable to unmarshal jobs dispatched")
	}
	err = json.Unmarshal([]byte(data["successful_jobs"]), &jobBatch.SuccessfulJobs)
	if err != nil{
		return JobBatch{}, fmt.Errorf("Unable to unmarshal successful jobs")
	}
	err = json.Unmarshal([]byte(data["failed_jobs"]), &jobBatch.FailedJobs)
	if err != nil{
		return JobBatch{}, fmt.Errorf("Unable to unmarshal failed jobs")
	}
	isLive, err := strconv.ParseBool(data["is_live"]) 
	if err != nil{
		return JobBatch{}, fmt.Errorf("Unable to unmarshal is live")
	}
	jobBatch.IsLive = isLive
	queueName := string(data["queue_name"])
	jobBatch.QueueName = queueName
	return jobBatch, nil
}

func (r RedisDriver) GetBatches() ([]JobBatch, error){
	var jobBatches []JobBatch
	keys, err := redis.Cache().Keys(context.Background(), "batch:*").Result()
	if err != nil{
		return nil, fmt.Errorf("Redis error")
	}
	for _, key := range keys {
		batch, err := r.GetBatch(key)
		if err != nil{
			return nil, fmt.Errorf("Redis error")
		}
		jobBatches = append(jobBatches, batch)
	}
	return jobBatches, nil
}

func (r RedisDriver) GetActiveBatches() ([]JobBatch, error){
	var jobBatches []JobBatch
	keys, err := redis.Cache().Keys(context.Background(), "batch:*").Result()
	fmt.Println("keys:", keys)
	if err != nil{
		return nil, fmt.Errorf("Redis error at keys")
	}
	for _, key := range keys {
		batch, err := r.GetBatch(key)
		if err != nil{
			fmt.Println("redis err:", err.Error())
			return nil, fmt.Errorf("Redis error at each")
		}
		if batch.IsLive{
			jobBatches = append(jobBatches, batch)
		}
	}
	return jobBatches, nil
}

func (r RedisDriver) GetBatchJobs(batchID, queue string, page, limit int) ([]Message, error) {
    if page < 1 {
        page = 1
    }

    if limit < 1 {
        limit = 100
    }

    start := int64((page - 1) * limit)
    stop := start + int64(limit) - 1

    key := "queue:batch:" + batchID + ":jobs"

    jobs, err := redis.Cache().
        LRange(context.Background(), key, start, stop).
        Result()

    if err != nil {
        return nil, err
    }

    messages := make([]Message, 0, len(jobs))

    for _, jobID := range jobs {
        message, err := r.GetJob(jobID, queue)
        if err != nil {
			fmt.Println("err at get job")
            return nil, err
        }

        messages = append(messages, message)
    }

    return messages, nil
}

func (r RedisDriver) GetProcessingJobs(queue string) ([]Message, error) {
    key := "processing:" + queue

    jobIDs, err := redis.Cache().
        LRange(context.Background(), key, 0, -1).
        Result()

    if err != nil {
        return nil, err
    }

    messages := make([]Message, 0, len(jobIDs))

    for _, jobID := range jobIDs {
        job, err := r.GetJob(jobID, queue)
        if err != nil {
            return nil, err
        }

        messages = append(messages, job)
    }

    return messages, nil
}

func (r RedisDriver) UpdateJob(message Message) error {
    data, err := json.Marshal(message)
    if err != nil {
        return err
    }

    return redis.Cache().
        HSet(context.Background(), "jobs:"+message.Queue, message.ID, data).
        Err()
}
func (r RedisDriver) StopLive(message Message)error{
	batchKey := "batch:" + message.BatchID
	err := redis.Cache().HSet(context.Background(), batchKey, "is_live", strconv.FormatBool(false)).Err()
	if err != nil{
		fmt.Println("Redis error", err)
		return fmt.Errorf("Redis error")
	}
	return nil
}
func (r RedisDriver) IsLive(jobBatch JobBatch) bool{
	jobDispatched := jobBatch.JobsDispatched
	processedJob := jobBatch.FailedJobs+jobBatch.SuccessfulJobs
	if processedJob < jobDispatched{
		return true
	}
	return false
}

func (r RedisDriver) updateLive(message Message) error{
	batchKey := "batch:" + message.BatchID
	data, err := r.GetBatch(batchKey)
	if err != nil{
		return err
	}
	if isLive := r.IsLive(data); !isLive{
		r.StopLive(message)
	}
	return nil
}

func (r RedisDriver) DeleteBatch(batchID string) error {
    keys := []string{
        "batch:" + batchID,
        "queue:batch:" + batchID + ":jobs",
		"jobs:"+batchID,
    }

    err := redis.Cache().
        Del(context.Background(), keys...).
        Err()

    if err != nil {
        return fmt.Errorf("failed to delete batch: %w", err)
    }
    return nil
}

const recoverJobScript = `
    local current = redis.call("HGET", KEYS[2], ARGV[1])

    if not current or current ~= ARGV[2] then
        return 0
    end

    local removed = redis.call("LREM", KEYS[1], 1, ARGV[1])

    if removed == 0 then
        return 0
    end

    redis.call("HSET", KEYS[2], ARGV[1], ARGV[3])
    redis.call("RPUSH", KEYS[3], ARGV[1])

    return 1
`
func (r RedisDriver) recoverJob(message Message) error {
    ctx := context.Background()

    processingKey := "processing:" + message.Queue
    jobsKey := "jobs:" + message.Queue
    pendingKey := "queue:" + message.Queue

    // Get the current stored message.
    oldData, err := redis.Cache().
        HGet(ctx, jobsKey, message.ID).
        Result()

    if err != nil {
        return fmt.Errorf("failed to retrieve job: %w", err)
    }

    var current Message

    if err := json.Unmarshal([]byte(oldData), &current); err != nil {
        return fmt.Errorf("failed to unmarshal job: %w", err)
    }

    // Verify that the job is still processing.
    if current.Statue != string(StatusProcessing) {
        return nil
    }

    // Verify that the job has exceeded the recovery timeout.
    if current.StartedAt.IsZero() ||
        time.Since(current.StartedAt) < 5*time.Minute {
        return nil
    }

    // Prepare the recovered message.
    current.Statue = string(StatusPending)
    current.StartedAt = time.Time{}
    current.Attempt++

    newData, err := json.Marshal(current)
    if err != nil {
        return fmt.Errorf("failed to marshal recovered job: %w", err)
    }

    // Execute the atomic Redis operation.
    result, err := redis.Cache().Eval(
        ctx,
        recoverJobScript,
        []string{processingKey, jobsKey, pendingKey},
        current.ID,
        oldData,
        string(newData),
    ).Int()

    if err != nil {
        return fmt.Errorf("failed to recover job: %w", err)
    }

    if result == 0 {
        return nil
    }

    fmt.Println("Recovered job:", current.ID)

    return nil
}
func (r RedisDriver) Recovery() error {
	fmt.Println("recoving...")
    for _, queue := range QueueRegistered {
        messages, err := r.GetProcessingJobs(queue)
        if err != nil {
            return err
        }

        for _, message := range messages {
            if err := r.recoverJob(message); err != nil {
                return err
            }
        }
    }

    return nil
}

func (r RedisDriver) removeFromProcessing(message Message) error{

	processingkey := fmt.Sprintf("processing:%v", message.Queue)
	data, err := json.Marshal(message)
	if err != nil{
		return err
	}
	err = redis.Cache().LRem(context.Background(), processingkey, 1, data).Err()
	if err != nil{
		return err
	}
	return nil
}
func (r RedisDriver) Clear() error{
	return nil
}