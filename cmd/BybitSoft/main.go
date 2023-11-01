package main

import (
	"BybitSoft/internal/app"
	"fmt"
)

// []Account, waitingGroup, logger, config

func main() {
	fmt.Println("---- prod by kr1lbo -----")
	for {
		var choice string
		fmt.Println("--------------------------------------------------------")
		fmt.Println("1 - Check the balance of ByBit accounts\n" +
			"2 - Sell tokens on ByBit accounts\n" +
			"3 - Buy tokens on Bybit accounts\n" +
			"4 - Get information about the order\n" +
			"5 - Withdrawal of funds from ByBit accounts to metamasks\n" +
			"6 - Trade volume inflation\n" +
			"7 - Transfer token from FUND to SPOT\n" +
			"8 - Transfer token from SPOT to FUND\n" +
			"Press \"Enter\" if you want to exit")
		_, err := fmt.Scanf("%s\n", &choice)
		if err != nil {
			return
		}
		switch choice {
		case "":
			break
		case "1", "2", "3", "4", "5", "6", "7", "8":
			app.Starter(choice)
		default:
			fmt.Println("kidding?")
		}
		if choice == "" {
			fmt.Println("Exit....")
			_, _ = fmt.Scan()
			break
		}
	}
}
