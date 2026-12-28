package main

// Есть поток данных, в виде идентификаторов отелей (hotelIDs), для каждого отеля нужно:
// 1) сделать поисковый запрос (search), запрос выполняется 500ms;
// 2) отправить результаты в канал;
// 3) прочитать результаты из канала и вывести на экран.

/*
func main() {
	hotelIDs := getHotels()
	// здесь ваш код

	println(hotelIDs)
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
*/
