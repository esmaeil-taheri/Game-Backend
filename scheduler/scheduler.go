package scheduler

import (
	"fmt"
	"gameauth_v2/param"
	"gameauth_v2/service/matchingservice"
	"sync"
	"time"

	"github.com/go-co-op/gocron"
)

type Scheduler struct {
	sch *gocron.Scheduler
	matchSvc matchingservice.Service
}

func New(matchSvc matchingservice.Service) Scheduler {
	return Scheduler{
		matchSvc: matchSvc,
		sch: gocron.NewScheduler(time.UTC),
	}
}

func (s Scheduler) Start(done <- chan bool, wg *sync.WaitGroup) {
	defer wg.Done()

	s.sch.Every(3).Second().Do(s.MatchWaitedUsers)

	s.sch.StartAsync()

	<- done
	// wait to finish job
	fmt.Println("stop scheduler...")
	s.sch.Stop()

}

func (s Scheduler) MatchWaitedUsers() {
	s.matchSvc.MatchWaitedUsers(param.MatchWaitedUsersRequest{})
}