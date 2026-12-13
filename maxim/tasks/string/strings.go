package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	// "strings"
)

// NOTE:1
func StringSize(s string) (bytes int, runes int) {
	bite := len(s)
	countRunes := []rune(s)
	return bite, len(countRunes)
}

// NOTE:3
func FirstRune(s string) (rune, bool) {

	if len(s) == 0 {
		var r rune
		return r, false
	} else {
		r := []rune(s)
		return rune(r[0]), true
	}
}

// NOTE:8
func IsPalindrome(s string) bool {
	r := []rune(s)

	//NOTE:я сделяль
	// l := len(r)
	// fmt.Println(l)
	// if l%2 != 0 {
	// 	l -= 1
	// 	for i := 0; i < (len(r))/2; i++ {
	// 		if r[i] != r[l-i] {
	// 			return false
	// 		}
	// 	}
	// } else {
	//
	// 	for i := 0; i < (len(r))/2; i++ {
	// 		if r[i] != r[l-1-i] {
	// 			return false
	// 		}
	// 	}
	// }

	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		if r[i] != r[j] {
			return false
		}
	}

	return true
}

// NOTE:10
func NormalizeSpaces(s string) string {
	var out []rune
	inSpace := false

	for _, r := range s {
		if unicode.IsSpace(r) {
			inSpace = true
			continue
		}
		if inSpace && len(out) > 0 {
			out = append(out, ' ')
		}
		inSpace = false
		out = append(out, r)
	}

	return string(out)
	// if unicode.IsSpace(len(r)-1 ){
	//
	// }
	// r = r[count:]
	// for i := len(r) - 1; i > 0; i-- {
	// 	if unicode.IsSpace(r[i]) {
	// 		r = r[:i]
	// 	} else {
	// 		break
	// 	}
	//
	// }
}

// NOTE:12
func IndexOf(s, sub string) int {
	rs := []rune(s)
	rsub := []rune(sub)
	if len(s) == 0 {
		return -1

	}
	if len(rsub) > len(s) {
		return -1
	}
	for i := 0; i < len(s); i++ {
		j := 0
		for j < len(rsub) && rs[i+j] == rsub[j] {
			j++
		}
		if j == len(rsub) {
			return i
		}
	}
	return -1
}

// TODO:: после созвона 03.09.26
// NOTE:14
// Подсчитайте все вхождения подстроки, включая пересекающиеся. Например, в "aaaa"
// строка "aa" встречается три раза.
func CountOverlapping(s, sub string) (int, error) {
	if len(sub) > len(s) {
		return 0, fmt.Errorf(" sub struct longer first")
	}
	if len(sub) == 0 || len(s) == 0 {
		return 0, fmt.Errorf("empty strung")
	}
	runS := []rune(s)
	runeSub := []rune(sub)
	count := 0
	for i := 0; i < len(runS); i++ {
		if runS[i] == runeSub[0] {
			var flag bool = true
			for j := 0; j < len(runeSub); j++ {
				if i+j >= len(runS) {
					flag = false
					break
				}
				if runS[i+j] != runeSub[j] {
					flag = false
					break
				}
			}
			if flag == true {
				count++
			}

		}
	}
	return count, nil
}

// NOTE:16
// Найдите самый длинный общий префикс всех строк в слайсе. Для пустого слайса
// верните пустую строку.
func LongestCommonPrefix(items []string) string {
	if len(items) == 1 {
		return items[0]
	}
	if len(items) == 0 {
		return ""
	}
	var str = items[0]
	for _, c := range items {
		if len(str) > len(c) {
			str = c
		}
	}
	count := 0
	for i := 1; i < len(items); i++ {
		for j := 0; j < len(str); j++ {
			if str[j] != items[i][j] {
				break

			} else {
				count++

			}
		}
		str = str[:count]
		count = 0
		// fmt.Println(len(str))
		// str = count
	}

	return str
}

// NOTE:18
// Соедините строки разделителем без strings.Join. Реализация не должна иметь
// квадратичную сложность из-за многократной конкатенации.
func Join(parts []string, sep string) string {

	//WARNING: o(n^2)
	// for i := 0; i < len(parts); i++ {
	// 	str = str + parts[i]
	// 	if i+1 < len(parts) {
	// 		str = str + sep
	// 	}
	// }
	//WARNING: o(n^2)
	// for i := 0; i < len(parts)-1; i++ {
	// 	parts[i] += sep
	// }
	// for _, v := range parts {
	// 	str = str + v
	// }
	//OPTIM:нейронка дала если есть другие варианты более простые то хотелось бы увидеть
	// if len(parts) == 0 {
	// 	return ""
	// }
	// var lengthString = 0
	// for _, v := range parts {
	// 	lengthString += len(v)
	// }
	// lengthString += (len(parts) - 1) * len(sep)
	// var str strings.Builder
	// str.Grow(lengthString)
	// // for i := 0; i < len(parts)-1; i++ {
	// // 	str.WriteRune(parts)parts[i] += sep
	// // }
	// for i, v := range parts {
	// 	str.WriteString(v)
	// 	if i+1 < len(parts) {
	// 		str.WriteString(sep)
	// 	}
	// }
	// var sr string = str.String()
	// return sr

	// //NOTE:еще идейка
	if len(parts) == 0 {
		return ""
	}

	lengthString := 0
	for _, v := range parts {
		lengthString += len(v)
	}
	lengthString += len(sep) * (len(parts) - 1)

	sr := make([]byte, lengthString)
	pos := 0

	for i := 0; i < len(parts); i++ {
		// Копируем слово
		for j := 0; j < len(parts[i]); j++ {
			sr[pos] = parts[i][j]
			pos++
		}
		// Копируем разделитель (если не последнее слово)
		if i < len(parts)-1 {
			for j := 0; j < len(sep); j++ {
				sr[pos] = sep[j]
				pos++
			}
		}
	}

	return string(sr)

}

// NOTE:21
// Реализуйте RLE-сжатие по Unicode-символам. Формат результата: количество,
// двоеточие, символ; группы разделяются точкой с запятой. Формат должен однозначно
// работать и для цифр, и для знаков пунктуации.
func EncodeRLE(s string) string {
	if s == "" {

		fmt.Errorf("zero veluse")
		return ""
	}
	count := 1
	r := []rune(s)
	var str string

	for i := 1; i < len(r); i++ {
		if r[i] == r[i-1] {
			count++
		} else {
			if !unicode.IsSymbol(r[i]) {

				str = str + strconv.Itoa(count)
				str = str + string(r[len(r[len(r)-1:])])
				count = 1
			}
		}
		// if i == len(s)-1 {
		//
		// 	str = str + strconv.Itoa(counte)
		// 	str = str + string(r[i-1])
		// }
	}
	str = str + strconv.Itoa(count)
	str = str + string(r[len(s)-1])
	return str
}

// NOTE:23
// Подсчитайте слова, считая разделителями любые последовательности
// Unicode-пробелов.
func WordCount(s string) int {
	strings.TrimSpace(s)
	str := []rune(s)
	count := 0
	for i := 0; i < len(str); i++ {
		if str[i] == ' ' {
			if len(s) > i+1 {
				if str[i+1] != ' ' {

					count++
				}
			}
		}
	}
	return count
}

// TODO:: после созвона 11.12.26
// NOTE:25
type Address struct {
	City, Street string
	House        int
}
type Person struct {
	Name    string
	Address Address
}

func SameCity(a, b Person) bool {
	return a.Address.City == b.Address.City

}

// NOTE:27
type User struct {
	Name    string
	Sername string
}

func RemoveUserByID(users []User, id int) []User {
	if id > len(users)-1 || id < 0 {
		return users
	}
	copy(users[id:], users[id+1:])
	users = users[:len(users)-1]
	clear(users[len(users):])
	return users
}
func main() {
	var stringers = "Странные дела! Awada Kedawra \n OP musorok ne shey mne SroKK"
	fmt.Println(stringers)
	fmt.Println("#1")
	fmt.Println(StringSize(stringers))
	fmt.Println("#3")
	fmt.Println(FirstRune(stringers))
	fmt.Println("#8")
	fmt.Println(IsPalindrome("ШаЛаШ"))
	fmt.Println(IsPalindrome("аЛаШ"))
	fmt.Println("#10")
	fmt.Println(NormalizeSpaces(" ШаЛаШ"))
	fmt.Println(NormalizeSpaces("   ШаЛаШ"))
	fmt.Println(NormalizeSpaces("аЛ   аШ  "))
	fmt.Println(NormalizeSpaces("     "))
	fmt.Println(NormalizeSpaces(" a b "))
	fmt.Println(NormalizeSpaces(" 12333"))
	fmt.Println("------#12")
	fmt.Println(IndexOf(stringers, "дела"))
	fmt.Println(IndexOf("ab", "x"))
	fmt.Println(IndexOf(stringers, "Kedawra \n"))
	fmt.Println(IndexOf("ab", "ab"))
	fmt.Println(IndexOf("aab", "ab"))
	fmt.Println("#14")
	fmt.Println(CountOverlapping("aaaa", "aa"))
	fmt.Println(CountOverlapping("aaaa", "aa"))
	fmt.Println(CountOverlapping("aaaa", ""))
	fmt.Println(CountOverlapping("aa  aa", "aa"))
	fmt.Println("#16")
	fmt.Println(LongestCommonPrefix([]string{"aaa", "aasss", "aaab"}))
	fmt.Println(LongestCommonPrefix([]string{"", "aasss", "aaab"}))
	fmt.Println(LongestCommonPrefix([]string{"abc", "aasss", "aaab"}))
	fmt.Println("#18")
	fmt.Println(Join([]string{"1", "12", "4"}, "+"))
	fmt.Println(Join([]string{"р", "1н2", "4"}, "+"))
	fmt.Println(Join([]string{}, ""))
	fmt.Println("#21")
	// fmt.Println(EncodeRLE("aaassssddd"))
	// var s string
	// fmt.Println(EncodeRLE("aaassssddddd"))
	// fmt.Println(EncodeRLE("asd"))
	// fmt.Println(EncodeRLE(s))
	// fmt.Println(EncodeRLE("яя"))
	// fmt.Println("#23")
	// fmt.Println(WordCount("aa aa aa "))
	// fmt.Println(WordCount("  aa a a  aa "))
	fmt.Println("-----#25----")
	a := Person{Name: "LOX",
		Address: Address{City: "Yar",
			Street: "123",
			House:  3}}
	b := Person{Name: "LOXushka",
		Address: Address{City: "Yar",
			Street: "123",
			House:  3}}
	fmt.Println(SameCity(a, b))
	b = Person{Name: "LOXushka",
		Address: Address{City: "sYar",
			Street: "123",
			House:  3}}
	fmt.Println(SameCity(a, b))
	fmt.Println("-----#27----")
	userStruct := []User{User{Name: "Lox", Sername: "lo"}, User{Name: "as", Sername: "as"}, User{Name: "sa", Sername: "qw"}}
	fmt.Println(RemoveUserByID(userStruct, 1))
}
