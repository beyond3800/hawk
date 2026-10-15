package scheduler

import (

	"github.com/beyond3800/hawk/internal/schedule"
)



func scheduler() *schedule.Scheduler{
	return schedule.New()
}

func EveryDay(at string, fn schedule.Task){
	scheduler().EveryDay(at, fn)
}

func EverySeconds(fn schedule.Task){
	scheduler().EverySeconds(fn)
}

func EveryMinute(fn schedule.Task){
	scheduler().EveryMinute(fn)
}

func All() *schedule.Schedule{
	return &schedule.Schedule{}
}

func Run(){
	scheduler().Run()
}
// func EveryDay(at string, fn schedule.Task){
// 	scheduler().EveryDay(at, fn)
// }