package queue

import (
	"fmt"
	"time"

	"github.com/beyond3800/hawk/id"
)

type JobStatus string

const (
	StatusPending    JobStatus = "pending"
	StatusProcessing JobStatus = "processing"
	StatusCompleted  JobStatus = "completed"
	StatusDead       JobStatus = "dead"
)

type Message struct {
	ID        string `json:"id" db:"id"`
	Job       string `json:"job" db:"job"`
	Queue     string `json:"queue" db:"queue"`
	Payload   []byte `json:"payload" db:"payload"`
	BatchID   string `json:"batch_id" db:"batch_id"`
	Attempt   int    `attempt:"attempt" db:"attempt"`
	Statue    string `statue:"statue" db:"statue"`
	StartedAt time.Time `json:"started_at" db:"started_at"`
}

var queueDriver QueueDriver

type QueueDriver interface {
	Push(message Message) error
	Pop(key string) (*Message, error)
	Completed(message Message) error
	RePush(message Message) error
	SaveBatch(numOfJob int, batchID, queueName string) error
	Monitoring(batchID string) (JobBatch,error)
	Dead(message Message) error
	GetJob(jobID, queue string) (Message, error)
	GetJobs(page, limit int, status JobStatus, queue string) ([]Message, error)
	GetBatch(key string) (JobBatch, error)
	GetBatchJobs(batchID, queue string, page, limit int) ([]Message, error)
	GetBatches() ([]JobBatch, error)
	GetActiveBatches() ([]JobBatch, error)
	Recovery() error
	IsLive(jobBatch JobBatch) bool
	StopLive(message Message)error
	Delete(message Message, key string) error
	DeleteBatch(batchID string) error
	Clear() error
	
}

type JobBatch struct {
	ID              string  `json:"id" db:"id"`
	JobsDispatched  int     `json:"jobs_dispatched" db:"jobs_dispatched"`
	SuccessfulJobs  int     `json:"successful_jobs" db:"successful_jobs"`
	FailedJobs      int     `json:"failed_jobs" db:"failed_jobs"`
	IsLive          bool    `json:"is_live" db:"is_live"`
	QueueName       string  `json:"queue_name" db:"queue_name"`
}

type QueueManager struct {
	driver QueueDriver
}

var Queue *QueueManager

func SetQueueDriver(driver QueueDriver) {
	queueDriver = driver
}

func NewQueue() *QueueManager {
	return &QueueManager{
		driver: queueDriver,
	}
}

func (q *QueueManager) Dispatch(message *Message) error {
	message.Attempt = 1
	return q.driver.Push(*message)
}

func (q *QueueManager) DispatchBatch(messages []*Message, job Job) (string, error) {
	
	batchID := id.New()

	err := q.driver.SaveBatch(len(messages), batchID, job.Queue())
	if err != nil{
		fmt.Println(err)
		return "",err
	}
	for _, job := range messages{
		job.BatchID = batchID
		err := q.Dispatch(job)
		if err != nil{
			return "",err
		}
	}
	return batchID, nil
}

func (q *QueueManager) MonitorBatch(batchID string) (JobBatch, error){
	return q.driver.Monitoring(batchID)
}

func (q *QueueManager) GetBatch(key string) (JobBatch, error){
	return q.driver.GetBatch(key)
}

func (q *QueueManager) GetBatchJobs(batchID, queue string, page, limit int) ([]Message, error){
	return q.driver.GetBatchJobs(batchID, queue, page, limit)
}

func (q *QueueManager) GetBatches() ([]JobBatch, error){
	return q.driver.GetBatches()
}

func (q *QueueManager) GetActiveBatches() ([]JobBatch, error){
	return q.driver.GetActiveBatches()
}
func (q *QueueManager) GetJob(jobID, queue string) (Message, error){
	return q.driver.GetJob(jobID, queue)
}

func (q *QueueManager) GetJobs(page, limit int, status JobStatus, queue string) ([]Message, error){
	return q.driver.GetJobs(page, limit, status, queue)
}

func (q *QueueManager) DeleteBatch(batchID string) error{
	return q.driver.DeleteBatch(batchID)
}