package gocrawler

import (
	"fmt"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getH1FromHTML(html string) (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return "", fmt.Errorf("can't make doc")
	}

	results := make([]string, 0)
	doc.Find("h1").Each(func(i int, s *goquery.Selection) {
		results = append(results, s.Text())
	})

	return strings.Join(results, ";"), nil
}

func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	main := doc.Find("main")

	if main.Length() > 0 {
		return main.Find("p").First().Text()
	}

	return doc.Find("p").First().Text()
}
