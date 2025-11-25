## Or-channel
Функция объединения одного или более done каналов, так чтобы возвращаемый канал закрывался, 

как только закроется любой из входных каналов
## Установка
```
 github.com/asdfwa1/wbl4/task1-func_or_channel
 ```
## Пример использования
```
package main

import (
	"fmt"
	"time"

	"github.com/asdfwa1/wbl4/task1-func_or_channel/or"
)

func main() {
	sig := func(after time.Duration) <-chan interface{} {
		c := make(chan interface{})
		go func() {
			defer close(c)
			time.Sleep(after)
		}()

		return c
	}

	start := time.Now()
	<-or.Or(
		sig(2*time.Hour),
		sig(5*time.Minute),
		sig(5*time.Second),
		sig(1*time.Hour),
		sig(1*time.Minute),
	)
	fmt.Printf("done after %v", time.Since(start))
}
```
