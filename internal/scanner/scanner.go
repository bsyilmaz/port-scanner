package scanner

import (
	"context"
	"fmt"
	"net"
	"sort"
	"sync"
	"time"
)

type Options struct {
	Host        string
	Concurrency int
	Timeout     time.Duration
}

type State int

const (
	StateClosed State = iota
	StateOpen
)

func (s State) String() string {
	switch s {
	case StateOpen:
		return "open"
	default:
		return "closed"
	}
}

type Result struct {
	Port    int
	State   State
	Service string
	Latency time.Duration
}

type Service struct {
	opts   Options
	dialer net.Dialer
}

func New(opts Options) *Service {
	return &Service{
		opts:   opts,
		dialer: net.Dialer{Timeout: opts.Timeout},
	}
}

func (s *Service) Scan(ctx context.Context, ports []int) []Result {
	results := make([]Result, len(ports))
	jobs := make(chan int, len(ports))
	for i := range ports {
		jobs <- i
	}
	close(jobs)

	var wg sync.WaitGroup
	for w := 0; w < s.opts.Concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for index := range jobs {
				if ctx.Err() != nil {
					return
				}
				results[index] = s.probe(ctx, ports[index])
			}
		}()
	}
	wg.Wait()

	sort.Slice(results, func(i, j int) bool { return results[i].Port < results[j].Port })
	return results
}

func (s *Service) probe(ctx context.Context, port int) Result {
	address := fmt.Sprintf("%s:%d", s.opts.Host, port)
	start := time.Now()
	conn, err := s.dialer.DialContext(ctx, "tcp", address)
	latency := time.Since(start)
	if err != nil {
		return Result{Port: port, State: StateClosed, Latency: latency}
	}
	_ = conn.Close()
	return Result{
		Port:    port,
		State:   StateOpen,
		Service: WellKnownService(port),
		Latency: latency,
	}
}
