package main

import (
	"fmt"
	"sync"
	"time"
)

// Есть поток данных, в виде идентификаторов отелей (hotelIDs), для каждого отеля нужно:
// 1) сделать поисковый запрос (search), запрос выполняется 500ms;
// 2) отправить результаты в канал;
// 3) прочитать результаты из канала и вывести на экран.

func main() {
	hotelIDs := getHotels()
	resultSearch := make(chan SearchResult)
	wg := &sync.WaitGroup{}

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go worker(hotelIDs, resultSearch, wg)

	}

	go func() {
		wg.Wait()
		close(resultSearch)
	}()

	for result := range resultSearch {
		fmt.Println(result)
	}

	// здесь ваш код

	println("exit")
}

func worker(hotelIDs chan int, resultSearch chan SearchResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for hotelId := range hotelIDs {
		result := search(hotelId)
		resultSearch <- result
	}
}

type SearchResult struct {
	HotelID int
}

func search(hotelID int) SearchResult {
	time.Sleep(time.Millisecond * 500)
	return SearchResult{HotelID: hotelID}
}

func getHotels() chan int {
	ch := make(chan int)
	go func() {
		for i := 1; i <= 10; i++ {
			ch <- i
		}
		close(ch)
	}()
	return ch
}
