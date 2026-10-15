package queue

import (
	"fmt"
	"testing"

	"github.com/beyond3800/hawk/internal/queue"
)
type SendEmail struct{
	UserID  string `json:"user_id"`
}

func (s SendEmail) Handle() error{
	fmt.Println("generating report card")
	return nil
} 
func (s SendEmail) Name() string{
	return "send_email"
} 
func (s SendEmail) Queue() string{
	return "emails"
} 
func (s SendEmail) Worker() int{
	return 1
} 
type ReportCard struct{
	UserID  string `json:"user_id"`
}

func (r ReportCard) Handle() error{
	fmt.Println("generating report card")
	return nil
} 
func (r ReportCard) Name() string{
	return "report_card"
} 
func (r ReportCard) Queue() string{
	return "reportCards"
} 



func TestJob(t *testing.T) {
	queue.SetQueueDriver(queue.RedisDriver{})
	err := Dispatch(t.Context(), SendEmail{UserID: "10"})
	t.Fatal(err)
}

// func TestWork(t *testing.T){
// 	NewQueue(RedisDriver{})
// 	Dispatch(t.Context(), SendEmail{UserID: "10"})
// 	Dispatch(t.Context(), ReportCard{UserID: "10"})
// }

// func TestWorker(t *testing.T){
// 	NewQueue(RedisDriver{})
// 	Dispatch(t.Context(), SendEmail{UserID: "10"})
// 	Dispatch(t.Context(), ReportCard{UserID: "10"})
// // 	for _, queue := range QueueRegistered {
// // 		fmt.Println(queue)
// // 		for{
// // 			message, err := Queue.driver.Pop(queue)
// // 			if err !=  nil{
// // 				fmt.Println(err)
// // 			}
// // 			if message.Attempt <= 3 || message.Statue != "completed"{
// // 				job := jobs[message.Job]
// // 				err = job.Handle()
// // 				fmt.Println("")
// // 			}
// // 			continue
// // 		}
// // 	}
// }


