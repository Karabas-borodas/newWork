package main

import (
	"fmt"
	// "io"
	"sync"
	"time"
)

func main() {
	// ch1 := make(chan string)
	fmt.Println("----1------")
	ch1 := firstMassage()
	mess := <-ch1
	fmt.Println(mess)

	fmt.Println("----2------")
	ch2 := make(chan int)
	go func() {
		SendNumber(42, ch2)
	}()
	res1 := <-ch2
	fmt.Println(res1)
	go func() {
		SendNumber(43, ch2)
	}()
	res1 = <-ch2
	fmt.Println(res1)
	fmt.Println("----3------")
	fmt.Println(Double(2))
	fmt.Println(Double(-2))
	fmt.Println("----4------")
	fmt.Println(Greet("Friend"))
	fmt.Println(Greet(""))
	fmt.Println("----5------")
	fmt.Println(SumAsync([]int{1, 2, 3, 4, -1, -2, -4}))
	fmt.Println(SumAsync([]int{}))
	fmt.Println("----6------")
	a := RuneCountAsync("123445")
	// time.Sleep(2 * time.Second)
	fmt.Println(a)
	fmt.Println(RuneCountAsync(""))
	fmt.Println("----7------")
	ch3 := make(chan bool)
	go func() {
		fmt.Println("готово")

		time.Sleep(0 * time.Second)
		ch3 <- true
	}()
	_ = <-ch3
	fmt.Println("конец")
	fmt.Println("----8------")
	n := Rectangle{3, 5}
	ch4 := make(chan int)
	go n.SendArea(ch4)
	fmt.Println(<-ch4)
	fmt.Println("----9------")
	fmt.Println(AnalyzePair(1, 1))
	fmt.Println(AnalyzePair(2, 1))
	// go fmt.Println(AnalyzePair(1, 1))
	fmt.Println("----10------")
	fmt.Println(SumNonNegative([]int{-3, -1, 2, -5}))
	fmt.Println("----11------")
	ch5 := Send3Mess()
	sl := make([]int, 3)
	//WARNING:
	//NOTE: go rutina легковесный поток
	//у системы есть треды планировщик распределяет на треды
	// как устроен планирвщик в го (будут придираться)
	//л
	// for v := range <-ch5 {
	// 	sl = append(sl, v)
	// }
	for v := range ch5 {
		//fmt.Println(ok)
		sl = append(sl, v)
	}
	fmt.Println(sl)
	// for v := range ch5 {
	// 	fmt.Println(v)

	// }
	fmt.Println("----12------")
	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Println(CopyThroughChannel(nums))
	nums1 := []int{4, 4, -1}
	fmt.Println(CopyThroughChannel(nums1))

	fmt.Println("----14------")
	chStr := make(chan struct{})
	// go func() {
	// 	for i := 1; i < 6; i++ {
	// 		fmt.Println(i)
	// 	}
	// 	chStr <- struct{}{}
	// }()
	// <-chStr
	go func() {
		for i := 1; i < 6; i++ {
			fmt.Println(i)
		}
		chStr <- struct{}{}

	}()
	<-chStr
	fmt.Println("все числа напечатаны")
	fmt.Println("----15------")
	fmt.Println(TwoResults(1, 3))
	fmt.Println("----17------")

	fmt.Println(SumHalves([]int{1, 1, 1}))
	fmt.Println(SumHalves([]int{1, 1, 1, 1}))
	fmt.Println(SumHalves(nil))
	fmt.Println("----18------")
	fmt.Println(Echo(3))
	fmt.Println("----20------")
	fmt.Println(CountSteps([]int{1, 1, 1, 1}))
	fmt.Println(CountSteps([]int{2, 3, 1, 1}))
	fmt.Println("----21------")
	ch6 := make(chan int, 3)
	ch6 <- 4
	ch6 <- 5
	ch6 <- 6
	for i := 0; i < 3; i++ {

		fmt.Println(<-ch6)
	}
	fmt.Println("----24------")
	fmt.Println(BufferedSequence(5))
	fmt.Println("----26------")
	i := 0
	for i < 20 {
		v := StartSquare(4)
		fmt.Println(<-v)
		i++
	}
	fmt.Println("----28------")
	fmt.Println(SumWithBuffer([]int{9, -9, 10, -8}))
	fmt.Println("----30------")
	fmt.Println(BufferedPair("123", "123"))
	fmt.Println(BufferedPair("33", "123"))
	fmt.Println(BufferedPair("", "123"))
	fmt.Println("----32------")
	go func() {
		ch2 <- 1
		ch2 <- 2
		ch2 <- 3

	}()
	// for i := 15; i < 20; i++ {
	// 	ch2 <- i
	// }
	fmt.Println(ReceiveN(ch2, 3))
	fmt.Println("----33------")
	chan1 := make(chan int)
	go SendAndClose(1, chan1)
	// close(chan1)
	v1, ok1 := <-chan1
	fmt.Println(v1, ok1) // Напечатает: 9 true

	// Второе чтение
	v2, ok2 := <-chan1
	fmt.Println(v2, ok2) // Напечатает: 0 false
	fmt.Println("----34------")
	slice := []int{}
	go func() {
		ch2 <- 0
		ch2 <- 5
		ch2 <- 0
		close(ch2)
	}()
	for {
		v1, ok := <-ch2
		if ok == false {
			break
		}
		slice = append(slice, v1)
	}

	fmt.Println(slice)

	fmt.Println("----35------")
	chan2 := make(chan int)
	go func() {
		// chan2 <- 1
		// chan2 <- 1
		close(chan2)
	}()
	fmt.Println(len(CollectRange(chan2)))
	fmt.Println("----37------")
	var count = 0
	for range EmptyInts() {
		count++
	}
	fmt.Println(count)
	fmt.Println("----40------")
	var wg sync.WaitGroup
	wg.Add(1)
	go func(wg *sync.WaitGroup) {
		defer wg.Done()
		fmt.Println("обработка завершена")
	}(&wg)
	wg.Wait()
	fmt.Println("выход")

	chh := make(chan struct{})
	go func() {
		fmt.Println("обработка завершена")
		close(chh)
	}()
	<-chh
	fmt.Println("выход")

	fmt.Println("----41------")
	ch2 = make(chan int)
	go func() {
		defer close(ch2)
		ch2 <- 1
		ch2 <- 2
		ch2 <- 3
	}()
	fmt.Println(SumStream(ch2))
	fmt.Println("----43------")
	ch1 = make(chan string)
	go func() {
		defer close(ch1)
		ch1 <- "1"
		ch1 <- "1"
		ch1 <- "2"
		ch1 <- "2"
	}()
	fmt.Println(WordCounts(ch1))

	ch1 = make(chan string)
	close(ch1)
	fmt.Println(len(WordCounts(ch1)))
	fmt.Println("----44------")

	ch1 = make(chan string)
	go func() {
		defer close(ch1)
		ch1 <- "1"
		ch1 <- "1"
		ch1 <- "2"
		ch1 <- "2"
	}()
	fmt.Println(JoinStream(ch1, "-"))

	ch1 = make(chan string)
	close(ch1)
	fmt.Println(JoinStream(ch1, "-"))
	fmt.Println("----46------")
	ch1 = make(chan string)
	go func() {
		defer close(ch1)
		ch1 <- "1"
		ch1 <- "1"
		ch1 <- "aa"
		ch1 <- "фы"
	}()
	fmt.Println(LongestWord(ch1))

	fmt.Println("----47------")
	ch := make(chan int, 5)
	go func() {
		ch <- 1
		ch <- 1
		ch <- 2
		ch <- 3
		ch <- 3
		close(ch)
	}()

	fmt.Println(Runs(ch)) // Выведет: [{1 2} {2 1} {3 2}]

	fmt.Println("-----50-----")

	ch = make(chan int, 5)
	go func() {
		ch <- 1
		ch <- 1
		ch <- 1
		ch <- 3
		ch <- 3
		close(ch)
	}()
	fmt.Println(TripleSums(ch)) // Выведет: [{1 2} {2 1} {3 2}]

	fmt.Println("-----51-----")
	// type Entry struct {
	// 	Key   string
	// 	Value int
	// }

	chEntr := make(chan Entry, 5)

	go func() {
		defer close(chEntr)
		chEntr <- Entry{"a", 1}
		chEntr <- Entry{"b", 1}
		chEntr <- Entry{"b", 2}
		chEntr <- Entry{"c", 2}
		chEntr <- Entry{"a", 3}
	}()
	fmt.Println(LastValues(chEntr)) // Выведет: [{1 2} {2 1} {3 2}]

	fmt.Println("-----53-----")
	chR := make(chan rune)
	go func() {
		defer close(chR)
		chR <- '('
		chR <- ')'
		// chR <- '('
		chR <- ')'
	}()
	fmt.Println(Balanced(chR)) // Выведет: [{1 2} {2 1} {3 2}]
	fmt.Println("-----55-----")

	ch11 := make(chan string)
	go func() {
		defer close(ch11)
		ch11 <- "a"
		ch11 <- "b"
		ch11 <- "b"
		ch11 <- "c"
		ch11 <- "a"
	}()
	fmt.Println(FirstUnique(ch11)) // Выведет: [{1 2} {2 1} {3 2}]

	fmt.Println("-----56-----")

	// Создаем срез из 3 строк. Каждая строка - это отдельный срез.
	matr := make([][]int, 3)
	// Выделяем память под каждую строку (разной длины)
	matr[0] = make([]int, 2)
	matr[1] = make([]int, 3)
	matr[2] = make([]int, 2)
	// Теперь можно присваивать значения
	matr[0][0] = 6
	matr[0][1] = 6
	matr[1][0] = 0
	matr[1][1] = 0
	matr[1][2] = 0
	matr[2][0] = 1
	matr[2][1] = 2

	fmt.Println(RowSums(matr)) // Выведет: [12 0 3]}
	matr2 := [][]int{}
	// Выделяем память под каждую строку (разной длины)

	fmt.Println(RowSums(matr2)) // Выведет: [12 0 3]}
	fmt.Println("-----57-----")

	fmt.Println(OrderedSquares([]int{1, 2, 3, 4, 5})) // Выведет: [12 0 3]}

	fmt.Println("-----59-----")
	fmt.Println(FirstArrival([]string{"1", "2", "3", "4", "5"})) // Выведет: [12 0 3]}
	fmt.Println(FirstArrival([]string{"1", "2"}))                // Выведет: [12 0 3]}

	fmt.Println("-----60-----")
	fmt.Println(AllNonEmpty([]string{"", "4", "5"}))            // Выведет: [12 0 3]}
	fmt.Println(AllNonEmpty([]string{"1", "", "3", "4", "5"}))  // Выведет: [12 0 3]}
	fmt.Println(AllNonEmpty([]string{"1", "2", "3", "4", "5"})) // Выведет: [12 0 3]}

	fmt.Println("-----61-----")
	fmt.Println(TextMetrics(" п п п")) // Выведет: [12 0 3]}
	fmt.Println("-----62-----")
	prod := []Product{Product{ID: 0, Price: 3, Stock: 0}, Product{ID: 1, Price: 2, Stock: 2}, Product{ID: 3, Price: 1, Stock: 0}}
	fmt.Println(Cheapest(prod))
	prod = nil
	fmt.Println(Cheapest(prod))
}
