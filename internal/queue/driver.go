package queue

import (
	"fmt"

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
}

var queueDriver QueueDriver

type QueueDriver interface {
	Push(message Message) error
	Pop(queue string) (*Message, error)
	Completed(message Message) error
	RePush(message Message) error
	SaveBatch(numOfJob int, batchID string) error
	Monitoring(batchID string) (JobBatch,error)
	Dead(message Message) error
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
	return q.driver.Push(*message)
}

func (q *QueueManager) DispatchBatch(jobs []*Message) (string, error) {
	err := setUpMySQLTable()
	if err != nil {
		fmt.Println("err",err)
		return "", err
	}
	batchID := id.New()

	fmt.Println("new batch")
	err = q.driver.SaveBatch(len(jobs), batchID)
	if err != nil{
		fmt.Println(err)
		return "",err
	}
	for _, job := range jobs{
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