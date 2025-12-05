# Web crawler Project

This project is meant to be a learning exercise. Go is cool.

Allows to crawl a website starting from a given URL, with configurable concurrency and page limits. Exports the results to a CSV file.

## Getting Started

To use it, build it first:

```bash
go build -o crawler
```

Then run it with a starting URL:
```bash
./crawler http://example.com 1 100
```

OR

Directly run without building:
```bash
go run . http://example.com 1 100
```

## Command Line Arguments

- The first argument is the starting URL.
- The second argument is the maximum crawling concurrency. I like 5
- The third argument is the maximum number of pages to crawl. I like 100

## How to test

Run the tests with:
```bash
go test ./...
```