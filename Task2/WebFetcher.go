package task2

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func WebFetcher(url string, resultChan chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()

	duration := time.Duration(rand.Intn(2000)) * time.Millisecond
	time.Sleep(duration)

	resultChan <- fmt.Sprintf("Fetched: %s (waktu %v)", url, duration)
}
