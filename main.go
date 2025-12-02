package main

import (
	"fmt"
	"os"
)

func printPages(pages map[string]int) {
	for normalizedURL, count := range pages {
		fmt.Printf("%d - %s\n", count, normalizedURL)
	}
}

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Println("no website provided")
		os.Exit(1)
	}
	if len(args) > 2 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	rawURL := args[1]
	fmt.Printf("starting crawl of %v\n", rawURL)

	pages := map[string]int{}

	// // --- SETUP SIGINT HANDLER ---
	// sigChan := make(chan os.Signal, 1)
	// signal.Notify(sigChan, os.Interrupt, syscall.SIGINT)

	// go func() {
	// 	<-sigChan
	// 	fmt.Println("\n\nReceived SIGINT — printing pages collected so far:")
	// 	printPages(pages)
	// 	os.Exit(0)
	// }()
	// // -----------------------------

	crawlPage(rawURL, rawURL, pages)
	printPages(pages)

}
