package main
import "fmt"
import "bufio"
import "os"

func main() {
	// Prompt the user to enter their name
	fmt.Println("Please enter your name:")

	// Declare a variable to hold the user's name
	var name string

	// Create a new reader to read input from the standard input (stdin)
	read := bufio.NewReader(os.Stdin)
	
	// Read the user's input and store it in the 'name' variable
	name, _ = read.ReadString('\n')

	// Print the user's name to the console
	fmt.Println("Your name is " + name)
}