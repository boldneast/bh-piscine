package main

import "fmt"

func main() {
	correctPIN := "1234"
	var enteredPIN string
	fmt.Println("enter the PIN ?")
	fmt.Scanln(&enteredPIN)

	balance := 500
	
	accountActive := true
	
 	if correctPIN == enteredPIN {
		fmt.Println("the PIN is correct")

		if accountActive {
			var withdraw int
			fmt.Println("how much do you want to withdraw ?")
			fmt.Scanln(&withdraw)
			fmt.Println("account is active")

			if withdraw <= 0 {
				fmt.Println("inbalid amount ")
			} else if withdraw > balance {
				fmt.Println("Insufficient balance")
			}else{
				fmt.Println("your currnt balance is ",balance)
				answer := balance - withdraw
				balance = answer
				fmt.Println("withdrwa is succsessful")
				fmt.Println("your balance after the withdrwa is",balance)
			}
		}else {
			fmt.Println("account is not active")
		} 
	}else {
		fmt.Println("the PIN is not correct")
	}}