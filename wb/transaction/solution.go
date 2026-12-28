package main

import (
	"context"
	"database/sql"
)

// Реализовать worker, обрабатывающий transactional_queue
/*
CREATE TYPE queue_status AS ENUM (
'CREATED',
'PENDING',
'DONE'
)

CREATE TABLE transactional_queue (
id BIGSERIAL PRIMARY KEY,
message JSON,
status queue_status NOT NULL DEFAULT 'pending',
retries INT,

)
*/
// Нужно отправлять во внешний HTTP эндпоинт и в кафку (внутренности функций-отправителей реализовывать пока не нужно)
// Решение должно работать на нескольких подах

type Worker struct {
	db    *sql.DB
	limit int
}

func (w *Worker) Send(ctx context.Context) error {
	tx, err := w.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	messages, err := tx.Query(`
		SELECT id, retries, message
		FROM transactional_queue
		WHERE status = 'CREATED'
		ORDER BY id
		LIMIT $1
		FOR UPDATE SKIP LOCKED
	`, w.limit)
	if err != nil {
		return err
	}

	messagesIds := make([]int, 0) // Достаем ids

	// Сканируем полученные записи

	_, err = tx.Exec(`
		UPDATE transactional_queue
		SET status = 'PROCESSING'
		WHERE id = $1
	`, messagesIds)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	// Получаем записи из аутбокса

	err = sendHTTP(messages) // до 100 сообщений
	if err != nil {
		// добавлять в DLQ если retries достиг лимита
		_, err = w.db.Exec(`
			UPDATE transactional_queue
			SET status = 'ERROR',
			    retries = retries + 1
			WHERE id = $1
		`, err.Error(), messages)

		return err
	}

	err = sendKafka(messages)
	if err != nil {
		// аналогичная обработка ошибки
		return err
	}

	_, err = w.db.Exec(`
		UPDATE transactional_queue
		SET status = 'DONE'
		WHERE id = ANY($1)
	`, messagesIds)

	return err
}

func sendHTTP(messages []string) error {
	return nil
}

func sendKafka(messages []string) error {
	return nil
}
