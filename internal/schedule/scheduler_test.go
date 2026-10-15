package schedule

import (
	"fmt"
	"testing"
	"time"
)

func TestRegisterScheduler(t *testing.T) {
	schedulers := New()
	schedulers.EveryDay("12:00",func() {
		fmt.Println("everyday function")
	})
	schedulers.EveryDay("15:00",func() {
		fmt.Println("everyday function 2")
	})
	schedulers.EveryMinute(func() {
		fmt.Println("Runs every minute")
	})
	schedulers.EverySeconds(func() {
		fmt.Println("Runs every seconds")
	})

	schedulers.Run()
	// fmt.Println(schedulers.schedules)
}

func TestAddMinute(t *testing.T){
	now := time.Now()
	for{
		var nextMinute time.Time
		var lastRun time.Time
	
		if lastRun.IsZero(){
			nextMinute = now.Add(time.Second)
		}
		if lastRun.Compare(nextMinute) == 0 {
			nextMinute = now.Add(time.Second)
			fmt.Println("next minute")
		}
		
		lastRun = now
	}
}
func TestAddHour(t *testing.T){
	now := time.Now()

	nextMinute := now.Add(60 * time.Hour)
	fmt.Println(now, nextMinute)
}