package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
)

func writeCSVReport(pages map[string]PageData, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("can't create file")
	}

	writer := csv.NewWriter(file)

	// header
	writer.Write([]string{"page_url", "h1", "first_paragraph", "outgoing_link_urls", "image_urls"})

	for key := range pages {
		writer.Write([]string{pages[key].URL, pages[key].H1, pages[key].FirstParagraph, strings.Join(pages[key].OutgoingLinks, ";"), strings.Join(pages[key].ImageURLs, ";")})
	}

	return nil
}
