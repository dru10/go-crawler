package gocrawler

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

func normalizeURL(input string) (string, error) {
	parsed, err := url.Parse(input)
	if err != nil {
		return "", fmt.Errorf("can't parse")
	}

	host := strings.ToLower(parsed.Host)
	if tmp, _, _ := net.SplitHostPort(host); tmp != "" {
		host = tmp
	}
	path := strings.TrimRight(parsed.Path, "/")

	return fmt.Sprintf("%v%v", host, path), nil
}
