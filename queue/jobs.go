package queue



import (
	internalQueue "github.com/beyond3800/hawk/internal/queue"
)

func GetBatch(batchID string) (internalQueue.JobBatch, error) {
 internalBatch, err := internalQueue.Queue.GetBatch(batchID)
	if err != nil {
		return internalQueue.JobBatch{}, err
	}

	return internalBatch, nil
}
func GetBatchJobs(batchID, queue string, page, limit int) ([]internalQueue.Message, error) {
	internalJobs, err := internalQueue.Queue.GetBatchJobs(batchID, queue, page, limit)
	if err != nil {
		return nil, err
	}
	return internalJobs, nil
}

func GetBatches() ([]internalQueue.JobBatch, error) {
	internalBatches, err := internalQueue.Queue.GetBatches()
	if err != nil {
		return nil, err
	}
	return internalBatches, nil
}

func GetActiveBatches() ([]internalQueue.JobBatch, error) {
	internalBatches, err := internalQueue.Queue.GetActiveBatches()
	if err != nil {
		return nil, err
	}
	return internalBatches, nil
}

func GetJob(jobID, queue string) (internalQueue.Message, error) {
	internalJob, err := internalQueue.Queue.GetJob(jobID, queue)
	if err != nil {
		return internalQueue.Message{}, err
	}
	return internalJob, nil
}

func GetJobs(page, limit int, status internalQueue.JobStatus, queue string) ([]internalQueue.Message, error) {
	internalJobs, err := internalQueue.Queue.GetJobs(page, limit, status, queue)
	if err != nil {
		return nil, err
	}
	return internalJobs, nil
}

func RegisteredQueues () []string{
	return internalQueue.QueueRegistered
}

func DeleteBatch(batchID string) error{
	return internalQueue.Queue.DeleteBatch(batchID)
}

var Completed = internalQueue.StatusCompleted
var Dead = internalQueue.StatusDead
var Pending = internalQueue.StatusPending
var Processing = internalQueue.StatusProcessing


