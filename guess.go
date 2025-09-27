package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	// Random seed
	rand.Seed(time.Now().UnixNano())
	secret := rand.Intn(100) + 1 // 1-100 random number

	fmt.Println("Welcome to Number Guessing Game!")
	fmt.Println("Guess a number between 1 and 100")

	var guess int
	attempts := 0

	for {
		fmt.Print("Enter your guess: ")
		fmt.Scan(&guess)
		attempts++

		if guess < secret {
			fmt.Println("Too low! Try again.")
		} else if guess > secret {
			fmt.Println("Too high! Try again.")
		} else {
			fmt.Printf("Congratulations! You guessed it in %d attempts.\n", attempts)
			break
		}
	}
}
