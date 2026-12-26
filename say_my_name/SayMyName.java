class SayMyName {
    public static void main(String[] args) {
        System.out.println("Please enter your name:");
        java.util.Scanner scanner = new java.util.Scanner(System.in);
        String name = scanner.nextLine();
        System.out.println("Your name is " + name);
    }
}