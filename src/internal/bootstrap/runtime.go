package bootstrap

import (
	"context"
	"sync"
)

type Runner interface {
	Start(ctx context.Context) error
}

type Runtime struct {
	services []Runner
}

func NewRuntime() *Runtime {
	return &Runtime{}
}

func (r *Runtime) Add(service Runner) {
	r.services = append(r.services, service)
}

func (r *Runtime) Run(ctx context.Context) error {
	if len(r.services) == 0 {
		<-ctx.Done()
		return nil
	}

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, len(r.services))

	var wg sync.WaitGroup

	for _, service := range r.services {
		wg.Add(1)

		go func(s Runner) {
			defer wg.Done()

			if err := s.Start(runCtx); err != nil {
				errCh <- err
			}
		}(service)
	}

	var firstErr error

	select {
	case <-ctx.Done():
	case err := <-errCh:
		firstErr = err
		cancel()
	}

	wg.Wait()

	close(errCh)

	if firstErr != nil {
		return firstErr
	}

	// If multiple services failed "at the same time", pick any.
	for err := range errCh {
		if err != nil {
			return err
		}
	}
	return nil
}
