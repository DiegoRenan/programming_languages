package main

import "fmt"
import "os"
import "bufio"

func main(){
	// Ask the user to type a word or phrase.
	fmt.Println("Please enter a string to check if it's a palindrome:")

	// Declare a variable to hold the user's input
	var palindrome string;

	// Create a new buffer io to read input from the os input (stdin)
	read := bufio.NewReader(os.Stdin)

	// Read the user's input and store it in the 'palindrome' variable
	palindrome = read.ReadString('\n')

	
}
