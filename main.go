package main

import (
	"fmt"
	"os"
)

func printPages(pages map[string]PageData) {
	idx := 0
	for normalizedURL, _ := range pages {
		fmt.Printf("%d - %s\n", idx, normalizedURL)
		idx++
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

	const maxConcurrency = 5
	cfg, err := configure(rawURL, maxConcurrency)
	if err != nil {
		fmt.Printf("Error - configure: %v", err)
		return
	}

	fmt.Printf("starting crawl of %v\n", rawURL)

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

	cfg.wg.Add(1)
	go cfg.crawlPage(rawURL)
	cfg.wg.Wait()

	printPages(cfg.pages)

}
