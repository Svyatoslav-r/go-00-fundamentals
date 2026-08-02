package main

import (
	"strings"

	"golang.org/x/tour/wc"
)

func WordCount(s string) map[string]int {
	wordList := strings.Fields(s)
	wordCountList := make(map[string]int)
	for _, v := range wordList {
		if _, ok := wordCountList[v]; ok {
			wordCountList[v]++
		} else {
			wordCountList[v] = 1
		}
	}
	return wordCountList
}
func ShortWordCount(s string) map[string]int {

	wordCountList := make(map[string]int)
	for _, v := range strings.Fields(s) {
		wordCountList[v]++
	}
	return wordCountList
}

func main() {
	wc.Test(ShortWordCount)
}
