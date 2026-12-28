package main

import (
	"fmt"
)

type service struct {
	mathProcessor MathProcessor
	registrator   Registrator
	cfg           Config
}

type Request struct {
	Args []string
}

type ReadCloser interface {
	Read(arg string) []byte
	Close() error
}

type Config struct {
	MinSum int
}

type MathProcessor interface {
	Process(data []byte, arg string) int
}

type Registrator interface {
	Register(sum int)
}

func (s *service) ProcessRequest(req Request, body ReadCloser) error {
	sum := 0

	for _, arg := range req.Args {
		go func() {
			data := body.Read(arg)
			result := s.mathProcessor.Process(data, arg)
			sum += result
		}()
	}

	if sum < s.cfg.MinSum {
		return fmt.Errorf("sum too low")
	}

	s.registrator.Register(sum)
	body.Close()

	return nil
}

/*
1 Замыкание на переменной цикла arg (до Go 1.22) будет работать некорректно
2 race condition на sum — горутины пишут без синхронизации
3 Нет WaitGroup - sum проверяется до завершения горутин
4 body.Close() после return - если ошибка, body не закроется
5 Конкурентное чтение body - данные перемешиваются
*/
