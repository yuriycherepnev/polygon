package main

import "sync"

type B struct {
	m     map[int]int
	mutex sync.Mutex
}

func (b *B) Write(i int) {
	b.mutex.Lock()
	b.m[i]++
	b.mutex.Unlock()
}

/*
Три ошибки:

❌ value receiver (b B) копирует структуру при каждом вызове
Каждая горутина блокирует свою копию мьютекса — защиты ноль
Исправление: func (b *B) Write(i int)

❌ Нет defer на Unlock
Panic между Lock и Unlock → мьютекс заблокирован навсегда
Исправление: defer b.mutex.Unlock()

❌ Map не потокобезопасна
Concurrent write = fatal error (приложение падает, recover не спасет)
*/
