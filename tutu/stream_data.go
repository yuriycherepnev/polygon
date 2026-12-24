/*
Есть поток данных, в виде идентификаторов отелей,
для каждого отеля нужно сделать поисковый запрос
(запрос выполняется минимум 500ms) и отправить результаты в другой поток.
*/

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type SearchResult struct {
	HotelID int
}

func search(id int) SearchResult {
	time.Sleep(500 * time.Millisecond)
	num := rand.Int()
	return SearchResult{
		HotelID: num,
	}
}

func worker(jobs chan int, results chan SearchResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		result := search(job)
		results <- result
	}
}

func main() {
	jobs := make(chan int, 50)
	results := make(chan SearchResult, 50)
	wg := &sync.WaitGroup{}

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go worker(jobs, results, wg)
	}

	go func() {
		for i := 0; i < 50; i++ {
			jobs <- i
		}
		close(jobs)
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	for result := range results {
		fmt.Println(result)
	}
}
