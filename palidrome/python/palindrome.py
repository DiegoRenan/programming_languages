print("Please enter a string to check if it's a palindrome:")
user_message = input()
msg = user_message.lower().replace(" ", "")
left = 0
right = len(msg) - 1
while left < right:
    if not msg[left].isalpha(): 
        left += 1
    elif not msg[right].isalpha():
        right -= 1
    else:
        if msg[left] != msg[right]:
            print("The string is not a palindrome.")
            break
        else:
            left += 1
            right -= 1
else:
    print("The string is a palindrome.")

    
