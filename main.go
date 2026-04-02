package main

import (
	"fmt"
	"time"

	"github.com/crunchydosa123/gomon"
)

type DummyService struct{}

func (d DummyService) Name() string             { return "dummy" }
func (d DummyService) Internval() time.Duration { return 2 * time.Second }
func (d DummyService) Check() (gomon.Metric, error) {
	return gomon.Metric{
		ServiceName: "dummy",
		Status:      1,
		Timestamp:   time.Now(),
	}, nil
}

func main() {
	g := gomon.New()
	dummyService := gomon.Service{
		Name:     "dummy",
		URL:      "http://localhost:8080/test",
		Interval: 2 * time.Second,
	}

	g.Register(dummyService)

	go g.Start()

	for m := range g.Subscribe() {
		fmt.Println(m)
	}

}
