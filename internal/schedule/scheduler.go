package schedule

import (
	_"fmt"
	"sync"
	"time"
)

type Task func ()

type scheduleType string

const(
	daily     scheduleType = "daily"
	minute    scheduleType = "every_minute"
	seconds   scheduleType = "every_seconds"
)


type Schedule struct {
	Day         time.Weekday
	Type        string
	RunAt       string
	Task        Task
	LastRun  time.Time
}

type Scheduler struct {
	schedules   []Schedule
	mu          sync.Mutex
}


func (s *Scheduler) EveryDay(at string, fn func ()){
	s.mu.Lock()

	defer s.mu.Unlock()
	schedule := Schedule{
		Type: string(daily),
		Day: time.Now().Weekday(),
		RunAt: at,
		Task: fn,
	}
	s.schedules = append(s.schedules, schedule)
}
func (s *Scheduler) EveryMinute(fn func ()){
	s.mu.Lock()

	defer s.mu.Unlock()
	schedule := Schedule{
		Type: string(minute),
		Day: time.Now().Weekday(),
		RunAt: "60",
		Task: fn,
	}
	s.schedules = append(s.schedules, schedule)
}
func (s *Scheduler) EverySeconds(fn func ()){
	s.mu.Lock()

	defer s.mu.Unlock()
	schedule := Schedule{
		Type: string(seconds),
		Day: time.Now().Weekday(),
		RunAt: "1",
		Task: fn,
	}
	s.schedules = append(s.schedules, schedule)
}


func (s *Scheduler) Run(){
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case now := <-ticker.C:
			s.check(now)
		}
	}
}

func (s *Scheduler) check(timeAt time.Time){
	s.mu.Lock()
	defer s.mu.Unlock()

	currentTime := timeAt.Format("15:04")

	for i := range s.schedules{
		schedule := &s.schedules[i]
		switch schedule.Type{
		case string(daily):
			if schedule.Day.String() != ""{
				if schedule.Day != timeAt.Weekday(){
					continue
				}
	
				if schedule.RunAt != currentTime{
					continue
				}
	
				if sameDay(schedule.LastRun, timeAt){
					continue
				}
				schedule.LastRun = timeAt
				go schedule.Task()
	
			}
		case string(minute):
			now := timeAt

			if schedule.LastRun.IsZero() ||
				now.Sub(schedule.LastRun) >= 60*time.Minute {

				go schedule.Task()
				schedule.LastRun = now
			}
		case string(seconds):
			go schedule.Task()
		}
		
	}
}

func sameDay(a, b time.Time) bool{
	if a.IsZero(){
		return false
	}
	return a.Year() == b.Year() && a.YearDay() == b.YearDay()
}

func New () *Scheduler{
	return &Scheduler{
		schedules: make([]Schedule, 0),
	}
}