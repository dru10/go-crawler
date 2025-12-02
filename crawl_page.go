package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

func getHTML(rawURL string) (string, error) {
	client := &http.Client{}
	request, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return "", fmt.Errorf("error creating request")
	}
	request.Header.Set("User-Agent", "GoCrawler/1.0")

	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("error making request")
	}
	defer response.Body.Close()

	if response.StatusCode >= 400 && response.StatusCode < 500 {
		return "", fmt.Errorf("status code = %v", response.StatusCode)
	}

	if contentType := response.Header.Get("content-type"); !strings.Contains(contentType, "text/html") {
		return "", fmt.Errorf("content type = %v", contentType)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", fmt.Errorf("can't read html body")
	}

	return string(body), nil
}

func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	base, err := url.Parse(rawBaseURL)
	if err != nil {
		fmt.Printf("can't parse url '%v'", rawBaseURL)
		return
	}
	current, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("can't parse url '%v'", rawCurrentURL)
		return
	}

	if base.Hostname() != current.Hostname() {
		return
	}

	currentNormalized, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("can't normalize url '%v'", rawCurrentURL)
		return
	}

	if _, ok := pages[currentNormalized]; ok {
		pages[currentNormalized] += 1
		return
	} else {
		pages[currentNormalized] = 1
	}

	html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Success! Retrieved html for url = '%v'\n", rawCurrentURL)

	allUrls, err := getURLsFromHTML(html, current)
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, url := range allUrls {
		crawlPage(rawBaseURL, url, pages)
	}
}
