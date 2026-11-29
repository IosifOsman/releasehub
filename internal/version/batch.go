package version

import (
	"context"
	"fmt"
	"sync"
)

type Result struct {
	Input   string
	Version Version
	Err     error
}

// ParseAll parses every input using `workers` goroutines.
// results[i] always corresponds to inputs[i].
func ParseAll(ctx context.Context, inputs []string, workers int) []Result {
	results := make([]Result, len(inputs))
	jobs := make(chan int) // we send the INDEX of each input, not the string

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for {
				select {
				case <-ctx.Done():
					fmt.Println("Worker received ctx. Returning")
					return
				case j, ok := <-jobs:
					if !ok {
						fmt.Println("No longer receiving jobs")
						return
					}
					results[j].Input = inputs[j]
					results[j].Version, results[j].Err = Parse(inputs[j])
				}
			}
		})
	}

send:
	for i := range inputs {
		select {
		case <-ctx.Done():
			fmt.Println("No longer receiving inputs")
			break send
		case jobs <- i:
			fmt.Println("Sending input", i)
		}
	}

	close(jobs)
	wg.Wait()
	return results
}
