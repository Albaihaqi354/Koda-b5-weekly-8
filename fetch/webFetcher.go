package fetch

import (
	"math/rand"
	"sync"
	"time"
)

func WebFetcher(url string, ch chan<- string, wg *sync.WaitGroup) {
	defer wg.Done()
	// time.Sleep(time.Millisecond * rand.Intn(100))
	r := rand.Intn(10000)
	time.Sleep(time.Duration(r) * time.Millisecond)

	ch <- "Fetched: " + url
}
