package gocrawler

import (
	"fmt"
	"net/url"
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

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("can't make doc: %w", err)
	}

	results := make([]string, 0)

	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists {
			return
		}

		parsed, err := url.Parse(href)
		if err != nil {
			return
		}

		if !parsed.IsAbs() {
			// relative url
			parsed = baseURL.ResolveReference(parsed)
		}
		results = append(results, parsed.String())

	})
	return results, nil
}

func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, fmt.Errorf("can't make doc: %w", err)
	}

	results := make([]string, 0)

	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("src")
		if !exists {
			return
		}

		parsed, err := url.Parse(href)
		if err != nil {
			return
		}

		if !parsed.IsAbs() {
			// relative url
			parsed = baseURL.ResolveReference(parsed)
		}
		results = append(results, parsed.String())

	})
	return results, nil
}

type PageData struct {
	URL            string
	H1             string
	FirstParagraph string
	OutgoingLinks  []string
	ImageURLs      []string
}

func extractPageData(html, pageURL string) PageData {
	h1, _ := getH1FromHTML(html)
	firstParagraph := getFirstParagraphFromHTML(html)

	processedPageURL, err := url.Parse(pageURL)
	if err != nil {
		return PageData{
			URL:            pageURL,
			H1:             h1,
			FirstParagraph: firstParagraph,
			OutgoingLinks:  nil,
			ImageURLs:      nil,
		}
	}

	urls, _ := getURLsFromHTML(html, processedPageURL)
	images, _ := getImagesFromHTML(html, processedPageURL)

	return PageData{
		URL:            pageURL,
		H1:             h1,
		FirstParagraph: firstParagraph,
		OutgoingLinks:  urls,
		ImageURLs:      images,
	}
}
