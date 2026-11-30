package main

import (
	"fmt"
)

func main() {
	slice := []int{1, 2, 3, 4, 5, 6, 2, 3, 1, 2}
	fmt.Println(slice)
	fmt.Println("#1")
	fmt.Println(CountInts(slice))
	fmt.Println("#5")
	fmt.Println(SortedKeys(ma))
	fmt.Println("#6")
	fmt.Println(SumValues(ma))
	fmt.Println(SumValues(empty))
	fmt.Println("#7")
	m, err := Invert(ma)
	fmt.Println(m)
	fmt.Println(err)
	fmt.Println("#9")
	DeleteZeroValues(ma)
	fmt.Println(mas)
	fmt.Println("#10")
	maq := map[string][]int{"1": {1, 2, 3},
		"2": {2, 3, 4}}
	maa := Clone(maq)
	maq["1"][0] = 3
	//maq["1"] = []int{3}
	fmt.Println((maa))
	fmt.Println(maq)
	fmt.Println("#12")
	b := []int{2, 5, 2}
	c := []int{}
	fmt.Println(Difference(b, c))
	fmt.Println("#15")
	result := UniqueFold([]string{"aABbcCssS", "aaaa", "AAAA", "B"})
	fmt.Println(result)
	fmt.Println("#16")
	fmt.Println(MostFrequent([]int{1, 1, 1, 2, 2}))
	fmt.Println(MostFrequent([]int{2, 2, 1, 1, 3}))
	fmt.Println("#18")
	fmt.Println(AreAnagrams("a\t A", "A \ta"))
	fmt.Println(AreAnagrams("ab", "Aa"))
	fmt.Println(
		AreAnagrams("кот ", "ток"))
	// fmt.Println("#19"
	// fmt.Println(WordFrequency("aa aa aa ad ad "))
	// fmt.Println(WordFrequency("aaaa, aaaa& ll4Y aa, ad ad "))
	// fmt.Println("#21")

	// fmt.Println(GroupByParity([]int{1, 2, 3, 4, 5, 6, 8, 9, 6}))
	fmt.Println("------24------")
	mq := make(map[string]int)
	mq["1"] = 1
	mq["2"] = 2
	empty := make(map[string]int)
	fmt.Println(MapValues(mq, f))
	fmt.Println(MapValues(empty, f))
	fmt.Println("------27------")
	mapsIntString := make(map[int]string)
	mapsIntString[1] = "first"
	mapsIntString[2] = "second"
	mapsIntString[3] = "third"
	mapsIntInt := make(map[int]int)
	mapsIntInt[1] = 5
	mapsIntInt[5] = 2
	mapsIntInt[3] = 3
	fmt.Println(InnerJoin(mapsIntString, mapsIntInt))

	fmt.Println("------30------")
	atestOrders := []Order{
		{ID: 101, UserID: 5, Amount: 500}, // Юзер 5
		{ID: 102, UserID: 2, Amount: 300}, // Юзер 2
		{ID: 103, UserID: 5, Amount: 150}, // Юзер 5
		{ID: 104, UserID: 8, Amount: 900}, // Юзер 8
		{ID: 105, UserID: 2, Amount: 450}, // Юзер 2
		{ID: 106, UserID: 5, Amount: 700}, // Юзер 5
	}
	fmt.Println(OrdersByUser(atestOrders))
}
