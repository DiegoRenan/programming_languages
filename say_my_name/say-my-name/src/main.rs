fn main() {
    println!("Please enter your name: ");
    let mut name = String::new();
    let stdin = std::io::stdin();
    stdin.read_line(&mut name);
    println!("Your name is {}", name.trim());
}
