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

func (cfg *config) crawlPage(rawCurrentURL string) {
	cfg.concurrencyControl <- struct{}{}
	defer func() {
		<-cfg.concurrencyControl
		cfg.wg.Done()
	}()

	if cfg.getNumPages() > cfg.maxPages {
		return
	}

	current, err := url.Parse(rawCurrentURL)
	if err != nil {
		fmt.Printf("can't parse url '%v'", rawCurrentURL)
		return
	}

	if cfg.baseUrl.Hostname() != current.Hostname() {
		return
	}

	currentNormalized, err := normalizeURL(rawCurrentURL)
	if err != nil {
		fmt.Printf("can't normalize url '%v'", rawCurrentURL)
		return
	}

	isFirst := cfg.addPageVisit(currentNormalized)
	if !isFirst {
		return
	}

	html, err := getHTML(rawCurrentURL)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Success! Retrieved html for url = '%v'\n", rawCurrentURL)

	pageData := extractPageData(html, rawCurrentURL)
	cfg.setPageData(currentNormalized, pageData)

	for _, nextURL := range pageData.OutgoingLinks {
		cfg.wg.Add(1)
		go cfg.crawlPage(nextURL)
	}
}
