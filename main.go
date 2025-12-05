package main

import (
	"fmt"
	"os"
	"strconv"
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
	if len(args) < 4 {
		fmt.Println("not enough arguments provided")
		fmt.Println("usage: crawler <baseURL> <maxConcurrency> <maxPages>")
		os.Exit(1)
	}
	if len(args) > 4 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}

	rawURL := args[1]
	maxConcurrency, _ := strconv.Atoi(args[2])
	maxPages, _ := strconv.Atoi(args[3])
	cfg, err := configure(rawURL, maxConcurrency, maxPages)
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

	writeCSVReport(cfg.pages, "report.csv")
}
