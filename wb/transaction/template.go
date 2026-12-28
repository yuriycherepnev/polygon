package main

// Реализовать worker, обрабатывающий transactional_queue
//
// CREATE TABLE transactional_queue
// (
//     id      bigserial primary key,
//     message json,
// );
//
// Нужно отправлять во внешний HTTP эндпоинт и в кафку (внутренности функций-отправителей реализовывать пока не нужно)
// Решение должно работать на нескольких подах

/*
type Worker struct {
}

func (w worker) Send (ctx context.Context) error {
	// получаем записи из аутбокса

	err = sendHTTP()
	if err != nil {

	}

	err = sendKafka()
	if err != nil {

	}

	// ???
}

func sendHTTP() error {
}

func sendKafka() error {
}

go func() {
	for {
		err := worker.Send(ctx)
		if err != nil {
		}
		time.Sleep(time.Minute * 5)
	}
}()
*/
