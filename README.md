# programming_languages

A guide to learning several programming languages at the same time.

The idea is simple: solve the same series of exercises in different languages. Comparing the solutions side by side shows what is programming logic (the same everywhere) and what is specific to each language. By the end of the series, the goal is for you to have a solid view of each language and be able to program in any one of them, or all of them, without difficulty.

## Languages

- Python
- Java
- Go
- Rust

## How to use this guide

1. Pick an exercise and read its description.
2. Write the algorithm in plain language, without thinking about any particular programming language. Save it as `algorithm.md`.
3. Implement the algorithm in one language.
4. Repeat in the others, following the same algorithm.
5. Compare the solutions: types, input and output, error handling, string manipulation.

Try to solve each exercise before looking at the solutions in this repository.

## Exercises

### 1. Say My Name

Ask for the user's name and print `Your name is <name>`. The name may have more than one word.

**What you practice:** program structure, input and output, variables and string concatenation.

Folder: [`say_my_name/`](say_my_name/)

### 2. Palindrome

Ask for a word or phrase and tell whether it is a palindrome, ignoring case, spaces and punctuation. Use two pointers, one at the start and one at the end.

**What you practice:** loops, conditionals, indexes and character manipulation.

Folder: [`palindrome/`](palindrome/)

## Solution progress

| Exercise       | Python | Java | Go | Rust |
|----------------|:------:|:----:|:--:|:----:|
| 1. Say My Name |   ✅   |  ✅  | ✅ |  ✅  |
| 2. Palindrome  |   ✅   |  ✅  | ✅ |  ⬜  |

## How to run

You need Python 3, the JDK (11 or later), Go and Rust (1.85 or later). Run the commands below from the repository root.

```bash
# Python
python3 say_my_name/python/say_my_name.py
python3 palindrome/python/palindrome.py

# Java (palindrome)
javac palindrome/java/Palindrome.java && java palindrome.java.Palindrome

# Java
java say_my_name/java/SayMyName.java

# Go
go run say_my_name/go/say_my_name.go
go run palindrome/go/palindrome.go

# Rust
cargo run --manifest-path say_my_name/rust/say-my-name/Cargo.toml
```
