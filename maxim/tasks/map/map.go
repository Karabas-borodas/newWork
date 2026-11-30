package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode"
)

var mas = map[string]int{
	"d": 0}
var ma = map[string]int{
	"d": 4,
	"b": 2,
	"c": 3,
	"a": 1,
	"k": 5,
}
var empty = map[string]int{}

// NOTE:1
func CountInts(nums []int) map[int]int {
	ma := make(map[int]int)
	for _, v := range nums {
		ma[v] += 1
	}
	return ma
}

// NOTE:5
func SortedKeys(m map[string]int) []string {
	slice := make([]string, 0)
	for i, _ := range m {
		slice = append(slice, i)
	}

	sort.StringSlice(slice).Sort()
	return slice
}

// NOTE:6
func SumValues(m map[string]int) int {
	summ := 0
	for _, v := range m {
		summ += v
	}
	return summ
}

// NOTE:7
func Invert(m map[string]int) (map[int]string, error) {
	ma := map[int]string{}
	for i, v := range m {
		if _, ok := ma[v]; ok {
			return ma, fmt.Errorf("second element ")
		} else {
			ma[v] = i
		}
	}
	return ma, nil
}

// NOTE:9
func DeleteZeroValues(m map[string]int) {
	for i, v := range m {
		if v == 0 {
			delete(m, i)
		}
	}
}

// NOTE:10
func Clone(m map[string][]int) map[string][]int {
	ma := make(map[string][]int)
	for i, v := range m {

		c := make([]int, len(v))
		for i, variable := range v {
			c[i] = variable
		}
		ma[i] = c
	}
	// ma["1"] = []int{5, 6}
	// m["1"] = []int{7, 7}
	return ma
}

// NOTE:12
func Difference(a, b []int) []int {
	ma := map[int]struct{}{}
	for _, v := range b {
		ma[v] = struct{}{}
	}
	slice := []int{}
	for _, v := range a {
		if _, ok := ma[v]; !ok {
			slice = append(slice, v)
			ma[v] = struct{}{}
		}
	}
	return slice
}

// TODO:: после созвона 03.09.26
// NOTE:15
func UniqueFold(words []string) []string {
	var str []string
	ma := map[string]struct{}{}
	for i := 0; i < len(words); i++ {
		s := strings.ToLower(words[i])
		if _, ok := ma[s]; !ok {
			ma[s] = struct{}{}
			str = append(str, words[i])
		}
	}
	return str
}

// NOTE:16
func MostFrequent(nums []int) (value int, count int, ok bool) {
	if len(nums) == 0 {
		return 0, 0, false
	}
	value = math.MaxInt
	m := map[int]int{}
	for _, v := range nums {
		if _, ok := m[v]; ok {
			m[v] += 1
		} else {
			m[v] = 1
		}
	}
	for v := range m {
		if m[v] > count || (m[v] == count && v < value) {
			count = m[v]
			value = v
		}
	}
	return value, count, true
}

// NOTE:18
func AreAnagrams(a, b string) bool {
	stA := []rune(strings.TrimSpace(strings.ToLower(a)))
	stB := []rune(strings.TrimSpace(strings.ToLower(b)))
	var stAA []rune
	var stBB []rune
	for _, v := range stA {
		if !unicode.IsSpace(v) {
			stAA = append(stAA, v)
		}
	}
	for _, v := range stB {
		if !unicode.IsSpace(v) {
			stBB = append(stBB, v)
		}
	}
	if len(stAA) != len(stBB) {
		return false
	}
	ma := make(map[rune]int)
	for _, v := range stA {
		ma[v]++
	}
	for _, v := range stB {
		ma[v]--
	}
	for _, c := range ma {
		if c != 0 {
			return false
		}
	}

	return true

}

// NOTE:19
// Напишите функцию WordFrequency(text string) map[string]int. Словом считается непрерывная
// последовательность Unicode-букв или цифр; регистр не учитывается.
func WordFrequency(text string) map[string]int {

	// firsrCount := 0
	st := []rune(strings.ToLower(text))
	mp := map[string]int{}
	start := -1 // -1 = "не внутри слова"
	for i, r := range st {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if start == -1 {
				start = i // начало слова
			}
		} else {
			if start != -1 {
				mp[string(st[start:i])]++
				start = -1
			}
		}
	}
	if start != -1 {
		mp[string(st[start:])]++
	}
	// if first< len(st) {
	// 	mp[string([first:len(st)])]++
	// }
	return mp

}

// NOTE: 21
// Напишите функцию GroupByParity(nums []int) map[string][]int с ключами even и odd.
// Относительный порядок чисел в каждой группе сохраните.
func GroupByParity(nums []int) map[string][]int {
	s := make(map[string][]int)
	// s["even"] = append(s["even"], 0)
	for _, v := range nums {
		if v%2 == 0 {
			s["even"] = append(s["even"], v)
		} else {

			s["odd"] = append(s["odd"], v)
		}
	}
	return s
}

// NOTE: 23
//WARNING: вообще не понятно задание
// Напишите функцию GroupAnagrams(words []string) [][]string. Порядок групп определяется первым
// словом каждой группы, порядок слов внутри группы должен совпадать с исходным.

//	func main() {
//		slice := []int{1, 2, 3, 4, 5, 6, 2, 3, 1, 2}
//		fmt.Println(slice)
//		fmt.Println("#1")
//		fmt.Println(CountInts(slice))
//		fmt.Println("#5")
//		fmt.Println(SortedKeys(ma))
//		fmt.Println("#6")
//		fmt.Println(SumValues(ma))
//		fmt.Println(SumValues(empty))
//		fmt.Println("#7")
//		m, err := Invert(ma)
//		fmt.Println(m)
//		fmt.Println(err)
//		fmt.Println("#9")
//		DeleteZeroValues(ma)
//		fmt.Println(mas)
//		fmt.Println("#10")
//		maq := map[string][]int{"1": {1, 2, 3},
//			"2": {2, 3, 4}}
//		maa := Clone(maq)
//		maq["1"] = []int{3}
//		fmt.Println((maa))
//		fmt.Println(maq)
//		fmt.Println("#12")
//		b := []int{2, 5, 2}
//		c := []int{}
//		fmt.Println(Difference(b, c))
//		fmt.Println("#15")
//		result := UniqueFold([]string{"aABbcCssS", "aaaa", "AAAA", "B"})
//		fmt.Println(result)
//		fmt.Println("#16")
//		fmt.Println(MostFrequent([]int{1, 1, 1, 2, 2}))
//		fmt.Println(MostFrequent([]int{2, 2, 1, 1, 3}))
//		fmt.Println("#18")
//		fmt.Println(AreAnagrams("aA", "Aa"))
//		fmt.Println(AreAnagrams("ab", "Aa"))
//	}
//
// NOTE: 24 1.1
func f(i int) int {
	i = i * 2
	return i
}
func MapValues(m map[string]int, f func(int) int) map[string]int {
	ma := m
	for v := range m {
		ma[v] = f(ma[v])
	}
	return ma
}

// NOTE: 27 1.2
type Row struct {
	ID    int
	Name  string
	Score int
}

func InnerJoin(left map[int]string, right map[int]int) []Row {
	out := make([]Row, 0)

	for v := range left {
		if _, ok := right[v]; ok {
			r := Row{}
			r.ID = v
			r.Name = left[v]
			r.Score = right[v]
			out = append(out, r)
		}
	}
	return out
}

// NOTE: 30 1.3
type Order struct {
	ID, UserID int
	Amount     int64
}

func OrdersByUser(orders []Order) map[int][]Order {
	out := make(map[int][]Order)
	for _, v := range orders {
		out[v.UserID] = append(out[v.UserID], v)
	}

	return out
}
