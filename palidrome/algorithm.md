# Palindrome

## Objective

Write a program that asks for a word or phrase and says whether it is a palindrome, that is, whether it reads the same forwards and backwards. Uppercase and lowercase letters are treated as equal, and any character that is not a letter is ignored.

Examples:

| Input                            | Palindrome? |
|----------------------------------|:-----------:|
| `Level`                          |     Yes     |
| `A man, a plan, a canal: Panama` |     Yes     |
| `Hello`                          |     No      |

## Algorithm

1. Ask the user to type a word or phrase.
2. Save the input in a variable called `message`.
3. Convert `message` to lowercase and save it in a variable called `palindrome`.
4. Set a pointer called `left` to the first character of `palindrome`.
5. Set a pointer called `right` to the last character of `palindrome`.
6. While `left` is before `right`:
   1. If the character at `left` is not a letter, move `left` one position forward.
   2. Otherwise, if the character at `right` is not a letter, move `right` one position backward.
   3. Otherwise, if the two letters are different, print `The message is not a palindrome` and stop.
   4. Otherwise, move `left` forward and `right` backward.
7. Print `The message is a palindrome`.

## What you learn

- How to convert a string to lowercase.
- How to access the characters of a string by their position.
- How to check whether a character is a letter.
- How to use the two-pointer technique.
- How to combine loops and conditionals, and how to leave a loop early.
- Why this solution is efficient: it reads each character at most once and does not need to build a reversed copy of the text.
