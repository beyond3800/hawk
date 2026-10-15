package queue

import internalJob"github.com/beyond3800/hawk/internal/queue"


func Register(job internalJob.Job) {
	internalJob.RegisterQueue(job.Queue())
	internalJob.RegisterJob(job.Name(), func() *internalJob.Job {
		return &job
	})
	internalJob.QueueWorkerNum[job.Queue()] = checkJobWorker(job)
}

type JobAttributes interface{
	Reties() int
}
type Workers interface{
	Worker() int
}
func checkJobWorker(job internalJob.Job) int{
	w, ok := job.(Workers)
	if ok{
		return w.Worker()
	}
	return 1
}