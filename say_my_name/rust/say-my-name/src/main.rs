fn main() {
    // Prompt the user to enter their name
    println!("Please enter your name: ");

    // Declare a variable to hold the user's name
    let mut name = String::new();

    // Create a new buffer io to read input from the standard input (stdin)
    let stdin = std::io::stdin();

    // Read the user's input and store it in the 'name' variable
    stdin.read_line(&mut name);

    // Print the user's name to the console
    println!("Your name is {}", name.trim());
}
