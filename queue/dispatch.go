package queue

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/beyond3800/hawk/id"
	internalQueue "github.com/beyond3800/hawk/internal/queue"
)

func Dispatch(ctx context.Context, job internalQueue.Job) error {
	newJob, err := createNewJob(job)
	err = internalQueue.Queue.Dispatch(newJob)
	fmt.Println(newJob.ID)
	return err
}


func createNewJob (job internalQueue.Job) (*internalQueue.Message, error){
	var data map[string]any
	rv := reflect.ValueOf(job)
	if rv.Kind() != reflect.Struct{
		return nil, fmt.Errorf("Must be a struct")
	}
	data = make(map[string]any)
	structType := rv.Type()
	for i := 0; i < structType.NumField(); i++ {
        field := structType.Field(i)
		fieldName := field.Tag.Get("json")
		fieldValue := rv.Field(i)
		
		data[fieldName] = fieldValue.Interface()
	}
	
	payload, err := json.Marshal(data)
	if err != nil{
		return nil, err
	}

	return  &internalQueue.Message{
		ID: id.New(),
		Job: job.Name(),
		Queue: job.Queue(),
		Attempt: 0,
		Payload: payload,
		Statue: "pending",
	},nil
}

var ErrEmptybatch = errors.New("cannot dispatch an empty batch")

type Batch struct{
	jobs []*internalQueue.Message

}
func (b *Batch) Add(job internalQueue.Job){
	mesage, err := createNewJob(job)
	if err != nil{
		fmt.Println(err)
	}
	b.jobs = append(b.jobs, mesage)
}

func DispatchByBatch(callback func(*Batch) error, job internalQueue.Job)  (string, error){
	batch := &Batch{}

	if err := callback(batch); err != nil{
		return "",nil
	}
	if len(batch.jobs) == 0{
		return "", ErrEmptybatch
	}
	
	return internalQueue.Queue.DispatchBatch(batch.jobs, job)
}

func Monitoring(batchID string) (internalQueue.JobBatch, error){
	return internalQueue.Queue.MonitorBatch(batchID)
}