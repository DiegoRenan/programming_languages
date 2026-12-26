package palindrome.java;
import java.util.Scanner;

class Palindrome {
    public static void main(String[] args) {
        // Ask the user to type a word or phrase.
        System.out.println("Please enter a string to check if it's a palindrome:");

         // Declare a variable to hold the user's input
        String palindrome = new String();

        // Create a new buffer io to read input from the os input (stdin)
        Scanner scanner = new Scanner(System.in);
        
        // Read the user's input and store it in the 'palindrome' variable
        palindrome = scanner.nextLine();

        // Convert user input to lowercase and save it in a variable called msg.
        String msg = palindrome.toLowerCase().replaceAll(" ", "");

        //Set a pointer called `left` to the first character of `palindrome`.
        Integer left = 0;

        //Set a pointer called `right` to the last character of `palindrome`
        Integer right = msg.length() - 1 ;

        // While `left` is before `right`:
        while ( right > left){

            //If the character at `left` is not a letter, move `left` one position forward.
            if (!Character.isLetter(msg.charAt(left)))
                left++;

            // Otherwise, if the character at `right` is not a letter, move `right` one position backward.
            else if(!Character.isLetter(msg.charAt(right)))
                right--;

            // Otherwise, if the two letters are different, print `The message is not a palindrome` and stop.
            else { 
                if(msg.charAt(left) != msg.charAt(right)){
                    System.out.println("The " + palindrome + "is not a palindrome");
                    return;

                // Otherwise, move `left` forward and `right` backward.
                } else {
                    left++;
                    right--;                    
                }
            }

        }

        System.out.println("The string " + palindrome +  " is a palindrome.");
    }
}