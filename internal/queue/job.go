package queue

import "slices"

type Job interface {
	Handle()  error
	Name()    string
	Queue()   string
}

var QueueWorkerNum = map[string]int{}

type JobFactory func() *Job

// var jobs JobRegistered

var JobRegistrations = map[string]JobFactory{}


func GetJob(name string) JobFactory{
	return JobRegistrations[name]
}
func RegisterJob (name string, job JobFactory){
	JobRegistrations[name] = job
}

func Jobs() map[string]JobFactory{
	return JobRegistrations
}

var QueueRegistered []string

func RegisterQueue(queue string) {
	QueueRegistered = append(QueueRegistered, queue)
}

func QueueExist(queue string) bool {
	return slices.Contains(QueueRegistered, queue)
}
