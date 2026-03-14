package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Error: go run main.go <arg1> <output_file>")
		return
	}

	InputFile := os.Args[1]

	Input, err := os.ReadFile(InputFile)
	if err != nil {
		fmt.Println("Error reading file, your file must be in .txt:", err)
		return
	}

	content := string(Input)

	content = mod(content)
	fmt.Println("File modified successfully:", content)

	err = os.WriteFile(os.Args[2], []byte(content), 0644)
	if err != nil {
		fmt.Println("Error while writing file:", err)
	}
}

func mod(word string) string {

	words := strings.Fields(word)
	start := -1
	end := -1

	for i := 0; i < len(words); i++ {
		inst := strings.ToLower(words[i])
		// case conversion
		switch {
		case inst == "(cap)" && i > 0:
			words[i-1] = strings.ToUpper(words[i-1][:1]) + strings.ToLower(words[i-1][1:])
			words = append(words[:i], words[i+1:]...)
		case inst == "(low)" && i > 0:
			words[i-1] = strings.ToLower(words[i-1])
			words = append(words[:i], words[i+1:]...)
		case inst == "(up)" && i > 0:
			words[i-1] = strings.ToUpper(words[i-1])
			words = append(words[:i], words[i+1:]...)
		case inst == "'":
			if start == -1 {
				start = i
			} else {
				end = i
				words[start] += strings.Join(words[start+1:end], " ") + "'"
				words = slices.Delete(words, start+1, end+1)
				i = start
				start = -1
				end = -1
			}
			// hex and bin handling
		case inst == "(hex)":
			if num, err := strconv.ParseInt(words[i-1], 16, 64); err == nil {
				words[i-1] = fmt.Sprintf("%d", num)
			} else {
				os.Exit(0)
			}
			words = append(words[:i], words[i+1:]...)
		case inst == "(bin)":
			if num, err := strconv.ParseInt(words[i-1], 2, 64); err == nil {
				words[i-1] = fmt.Sprintf("%d", num)
			} else {
				os.Exit(0)
			}
			words = append(words[:i], words[i+1:]...)
		}
		// commands with numbers
		if strings.Contains(words[i], "(cap,") {
			count, err := strconv.Atoi(strings.TrimRight(words[i+1], ")"))
			if err != nil {
				fmt.Println("Error during conversion")
				os.Exit(0)
			}
			for j := 1; j <= count; j++ {
				words[i-j] = strings.ToUpper(words[i-j][:1]) + strings.ToLower(words[i-j][1:])
			}
			words = append(words[:i], words[i+2:]...)
			i--
		}
		if strings.Contains(words[i], "(up,") {
			count, err := strconv.Atoi(strings.TrimRight(words[i+1], ")"))
			if err != nil {
				fmt.Println("Error during conversion")
				os.Exit(0)
			}
			for j := 1; j <= count; j++ {
				words[i-j] = strings.ToUpper(words[i-j])
			}
			words = append(words[:i], words[i+2:]...)
			i--
		}
		if strings.Contains(words[i], "(low,") {
			count, err := strconv.Atoi(strings.TrimRight(words[i+1], ")"))
			if err != nil {
				fmt.Println("Error during conversion")
				os.Exit(0)
			}
			for j := 1; j <= count; j++ {
				words[i-j] = strings.ToLower(words[i-j])
			}
			words = append(words[:i], words[i+2:]...)
		}
		// vowel
		if inst == "A" || inst == "a" {
			nextword := words[i+1]
			if strings.HasPrefix(nextword, "A") ||
				strings.HasPrefix(nextword, "a") ||
				strings.HasPrefix(nextword, "i") ||
				strings.HasPrefix(nextword, "I") ||
				strings.HasPrefix(nextword, "E") ||
				strings.HasPrefix(nextword, "e") ||
				strings.HasPrefix(nextword, "O") ||
				strings.HasPrefix(nextword, "o") ||
				strings.HasPrefix(nextword, "U") ||
				strings.HasPrefix(nextword, "u") ||
				strings.HasPrefix(nextword, "h") ||
				strings.HasPrefix(nextword, "H") {
				switch words[i] {
				case "a":
					words[i] = "an"
				case "A":
					words[i] = "An"
				default:
					words[i] = "an"
				}
			}

		}
	}
	// punctuations handling
	joined := strings.Join(words, " ")
	re1 := regexp.MustCompile(`\s*([.,!?:;])`)
	re2 := regexp.MustCompile(`'\s*(.*?)\s*'`)
	re3 := regexp.MustCompile(`([.,!?:;])([[:alpha:]])`)
	re4 := regexp.MustCompile(`\.\s+'`)
	re5 := regexp.MustCompile(`:'`)
	joined = re1.ReplaceAllString(joined, "$1")
	joined = re2.ReplaceAllString(joined, "'$1'")
	joined = re3.ReplaceAllString(joined, "$1 $2")
	joined = re4.ReplaceAllString(joined, ".'")
	joined = re5.ReplaceAllString(joined, ": '")
	return joined
}
