class SayMyName {
    public static void main(String[] args) {
        // Prompt the user to enter their name
        System.out.println("Please enter your name:");

        // Declare a variable to hold the user's name
        String name = String new();
        
        // Create a new buffer io to read input from the os input (stdin)
        java.util.Scanner scanner = new java.util.Scanner(System.in);

        // Read the user's input and store it in the 'name' variable
        name = scanner.nextLine();

        // Print the user's name to the console
        System.out.println("Your name is " + name);
    }
}