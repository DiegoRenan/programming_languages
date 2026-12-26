1. Ask the user to type a word or phrase.
2. Save the input in a variable called message.
3. Convert message to lowercase and save it in a variable called palindrome.
4. Set a pointer called left to the first character of palindrome.
5. Set a pointer called right to the last character of palindrome.
6. While left is before right:
     a. If the character at left is not a letter,
        move left one position forward.
     b. Otherwise, if the character at right is not a letter,
        move right one position backward.
     c. Otherwise, if the two letters are different,
        print "The message is not a palindrome" and stop.
     d. Otherwise, move left forward and right backward.
7. Print "The message is a palindrome".