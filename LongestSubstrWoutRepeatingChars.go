package LeetCodeSolutions

import (
	"fmt"
	"sync"
)

func lengthOfLongestSubstring(s string) int {
	chars := []rune(s)
	chrLen := len(chars)
	fmt.Println("Char len - ", chrLen)
	msg := make(chan int, chrLen)
	// msg := make([]chan int, chrLen)
	// for i := 0; i < len(msg); i++ {
	// 	msg[i] = make(chan int)
	// }

	maxLen := 0

	wg := new(sync.WaitGroup)
	for i := 0; i <= chrLen-1; i++ {
		wg.Add(1)
		go checkNonRepeatingSubstring(wg, &msg, &chars, i+1)
		//go checkNonRepeatingSubstring(&msg, chars, i+1)
	}
	wg.Wait()
	close(msg)
	for len := range msg {
		fmt.Println("Received - ", len)
		if len > maxLen {
			maxLen = len
		}
	}
	return maxLen
}

func checkNonRepeatingSubstring(wg *sync.WaitGroup, msg *chan int, r *[]rune, ss_size int) {
	defer wg.Done()
	checkedChar := make(map[rune]int)
	checkedSubStr := make(map[string]int)
	for i := 0; (i + ss_size) <= len(*r); i = i + 1 {
		clear(checkedChar)
		rX := *r
		subR := rX[i : i+ss_size]
		if checkedSubStr[string(subR)] > 0 {
			continue
		}
		checkedSubStr[string(subR)] = 1
		for j := 0; j < len(subR); j++ {
			if checkedChar[subR[j]] == 0 {
				checkedChar[subR[j]] = 1
			} else {
				checkedChar[subR[j]] = checkedChar[subR[j]] + 1
				checkedSubStr[string(subR)] = checkedSubStr[string(subR)] + 1
				//fmt.Println(string(subR))
				break
			}
		}
	}
	len_ss := 0
	for _, v := range checkedSubStr {
		if v == 1 {
			len_ss = ss_size
		}
	}
	clear(checkedChar)
	clear(checkedSubStr)
	// fmt.Println("Sending message on channel", ss_size)
	*msg <- len_ss
	// fmt.Println("Message sent -", len_ss)
}

func lengthOfLongestSubstring1(s string) int {
	chars := []rune(s)
	chrLen := len(chars)
	fmt.Println("Char len - ", chrLen)
	maxLen := 0

	for i := chrLen; i > 0; i-- {
		len := 0
		len = checkNonRepeatingSubstring1(&chars, i)
		if len > 0 {
			maxLen = len
			break
		}

	}
	return maxLen
}

func checkNonRepeatingSubstring1(r *[]rune, ss_size int) int {
	// func checkNonRepeatingSubstring(msg *chan int, r []rune, ss_size int) {
	checkedChar := make(map[rune]int)
	checkedSubStr := make(map[string]int)
	for i := 0; (i + ss_size) <= len(*r); i = i + 1 {
		clear(checkedChar)
		x := *r
		subR := x[i : i+ss_size]
		if checkedSubStr[string(subR)] > 0 {
			continue
		}
		checkedSubStr[string(subR)] = 1
		for j := 0; j < len(subR); j++ {
			if checkedChar[subR[j]] == 0 {
				checkedChar[subR[j]] = 1
			} else {
				checkedChar[subR[j]] = checkedChar[subR[j]] + 1
				checkedSubStr[string(subR)] = checkedSubStr[string(subR)] + 1
				//fmt.Println(string(subR))
				break
			}
		}
	}
	len_ss := 0
	for _, v := range checkedSubStr {
		if v == 1 {
			len_ss = ss_size
		}
	}
	clear(checkedChar)
	clear(checkedSubStr)
	return len_ss
}
