package main

import (
	"fmt"
	"os"
	"bufio"
	"strings"
	"unicode"
)


func main(){
	// Ask the user to type a word or phrase.
	fmt.Println("Please enter a string to check if it's a palindrome:")

	// Declare a variable to hold the user's input
	var palindrome string

	// Create a new buffer io to read input from the os input (stdin)
	read := bufio.NewReader(os.Stdin)

	// Read the user's input and store it in the 'palindrome' variable
	palindrome, _ = read.ReadString('\n')
	palindrome = strings.TrimSpace(palindrome)

	// Convert user input to lowercase and save it in a variable called msg.
	msg := strings.ToLower(strings.TrimSpace(palindrome))
	msg = strings.ReplaceAll(msg, " ", "")

	//Set a pointer called `left` to the first character of `palindrome`.
	left := 0

	//Set a pointer called `right` to the last character of `palindrome`.
	right := len(msg) - 1

	// Convert msg to a run to work if indexing
	imsg := []rune(msg)

	//While `left` is before `right`:
	for left < right {
		//If the character at `left` is not a letter, move `left` one position forward.
		if !unicode.IsLetter(imsg[left]) {
			left = left + 1
		// Otherwise, if the character at `right` is not a letter, move `right` one position backward.
		} else if !unicode.IsLetter(imsg[right]) {
			right = right - 1
		} else {
			// Otherwise, if the two letters are different, print `The message is not a palindrome` and stop.
			if msg[left] != msg[right] {
				fmt.Println("The " + palindrome + " is not a palindrome")
				return
			// Otherwise, move `left` forward and `right` backward.
			} else {
				left = left + 1
				right = right - 1
			}
		}
	}

	fmt.Println("The string \"" + palindrome +  "\" is a palindrome.")
}
