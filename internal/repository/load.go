package repository

import "sync"

// Result associates an operation result with its original row index. Err is
// reserved for the operation itself; inspection errors remain in Info.Err.
type Result struct {
	Index int
	Info  Info
	Err   error
}

type job struct {
	index int
	path  string
}

type operation func(string) (Info, error)

// Load inspects paths concurrently with a bounded number of workers. The
// returned channel is closed after every repository has been processed.
func Load(paths []string, workerCount int) <-chan Result {
	return run(paths, workerCount, func(path string) (Info, error) {
		return Inspect(path), nil
	})
}

func run(paths []string, workerCount int, operation operation) <-chan Result {
	results := make(chan Result, len(paths))
	if len(paths) == 0 {
		close(results)
		return results
	}

	workerCount = max(1, min(workerCount, len(paths)))
	jobs := make(chan job, len(paths))
	for index, path := range paths {
		jobs <- job{index: index, path: path}
	}
	close(jobs)

	var workers sync.WaitGroup
	workers.Add(workerCount)
	for range workerCount {
		go func() {
			defer workers.Done()
			for job := range jobs {
				info, err := operation(job.path)
				results <- Result{Index: job.index, Info: info, Err: err}
			}
		}()
	}

	go func() {
		workers.Wait()
		close(results)
	}()

	return results
}
