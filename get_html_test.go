package gocrawler

import (
	"net/url"
	"reflect"
	"testing"
)

func TestGetHTML(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		expected  string
	}{
		{
			name:      "basic sample",
			inputHTML: "<html><body><h1>Very good text</h1></body></html>",
			expected:  "Very good text",
		},
		{
			name:      "no h1 tag",
			inputHTML: "<html><body><h2>Very good text</h2></body></html>",
			expected:  "",
		},
		{
			name:      "many h1 tags",
			inputHTML: "<html><body><h1>Very good text</h1><h1>Also very good</h1></body></html>",
			expected:  "Very good text;Also very good",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getH1FromHTML(tc.inputHTML)
			if err != nil {
				t.Errorf("Test %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected result: '%v', actual: '%v'", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetParagraph(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		expected  string
	}{
		{
			name:      "No p tag",
			inputHTML: "<html><body><h1>Very good text</h1></body></html>",
			expected:  "",
		},
		{
			name:      "no p tag",
			inputHTML: "<html><body><p>Very good text</p></body></html>",
			expected:  "Very good text",
		},
		{
			name:      "many p tags",
			inputHTML: "<html><body><p>Very good text</p><p>Also very good</p></body></html>",
			expected:  "Very good text",
		},
		{
			name: "wrapped in main",
			inputHTML: `<html><body>
		<p>Outside paragraph.</p>
		<main>
			<p>Main paragraph.</p>
		</main>
	</body></html>`,
			expected: "Main paragraph.",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := getFirstParagraphFromHTML(tc.inputHTML)
			if actual != tc.expected {
				t.Errorf("Test %v - %s FAIL: expected result: '%v', actual: '%v'", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetURLs(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		inputURL  string
		expected  []string
	}{
		{
			name:      "absolute url",
			inputHTML: `<html><body><a href="https://blog.boot.dev"><span>Boot.dev</span></a></body></html>`,
			inputURL:  "https://blog.boot.dev",
			expected:  []string{"https://blog.boot.dev"},
		},
		{
			name:      "relative url",
			inputHTML: `<html><body><a href="/xyz"><span>Boot.dev</span></a></body></html>`,
			inputURL:  "https://blog.boot.dev",
			expected:  []string{"https://blog.boot.dev/xyz"},
		},
		{
			name:      "missing href",
			inputHTML: `<html><body><a><span>Boot.dev</span></a></body></html>`,
			inputURL:  "https://blog.boot.dev",
			expected:  []string{},
		},
		{
			name:      "no url",
			inputHTML: `<html><body><span>Boot.dev</span></a></body></html>`,
			inputURL:  "https://blog.boot.dev",
			expected:  []string{},
		},
		{
			name:      "multiple relative urls",
			inputHTML: `<html><body><a href="/xyz"><span>Boot.dev</span></a><a href="/abc"><span>Boot.dev2</span></a></body></html>`,
			inputURL:  "https://blog.boot.dev",
			expected: []string{
				"https://blog.boot.dev/xyz",
				"https://blog.boot.dev/abc",
			},
		},
		{
			name:      "multiple mixed urls",
			inputHTML: `<html><body><a href="/xyz"><span>Boot.dev</span></a><a href="/abc"><span>Boot.dev2</span></a><a href="https://blog.horia.dev/abc"><span>Boot.horia</span></a></body></html>`,
			inputURL:  "https://blog.boot.dev",
			expected: []string{
				"https://blog.boot.dev/xyz",
				"https://blog.boot.dev/abc",
				"https://blog.horia.dev/abc",
			},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - %s FAIL: couldn't parse input URL: %v", i, tc.name, err)
				return
			}

			actual, err := getURLsFromHTML(tc.inputHTML, baseURL)
			if err != nil {
				t.Fatalf("Test %v - %s FAIL: unexpected error: %v", i, tc.name, err)
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected %v, got %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
func TestGetImages(t *testing.T) {
	tests := []struct {
		name      string
		inputHTML string
		inputURL  string
		expected  []string
	}{
		{
			name:      "relative url",
			inputHTML: `<html><body><img src="/logo.png" alt="Logo"></body></html>`,
			inputURL:  "https://blog.boot.dev",
			expected:  []string{"https://blog.boot.dev/logo.png"},
		},
		{
			name:      "absolute url",
			inputHTML: `<html><body><img src="https://blog.boot.dev/logo.png" alt="Logo"></body></html>`,
			inputURL:  "https://blog.boot.dev",
			expected:  []string{"https://blog.boot.dev/logo.png"},
		},
		{
			name:      "missing attrs",
			inputHTML: `<html><body><img alt="Logo"></body></html>`,
			inputURL:  "https://blog.boot.dev",
			expected:  []string{},
		},
		{
			name:      "multiple mixed urls",
			inputHTML: `<html><body><img src="/xyz.webp"><p>Boot.dev</p><img src="/abc.png"><h1>My title</h1><a href="https://blog.horia.dev/abc"><span>Boot.horia</span></a></body></html>`,
			inputURL:  "https://blog.boot.dev",
			expected: []string{
				"https://blog.boot.dev/xyz.webp",
				"https://blog.boot.dev/abc.png",
			},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {

			baseURL, err := url.Parse(tc.inputURL)
			if err != nil {
				t.Errorf("Test %v - %s FAIL: couldn't parse input URL: %v", i, tc.name, err)
				return
			}

			actual, err := getImagesFromHTML(tc.inputHTML, baseURL)
			if err != nil {
				t.Fatalf("Test %v - %s FAIL: unexpected error: %v", i, tc.name, err)
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected %v, got %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestGetPageData(t *testing.T) {
	tests := []struct {
		name      string
		inputURL  string
		inputBody string
		expected  PageData
	}{
		{
			name:     "basic sample",
			inputURL: "https://blog.boot.dev",
			inputBody: `<html><body>
        <h1>Test Title</h1>
        <p>This is the first paragraph.</p>
        <a href="/link1">Link 1</a>
        <img src="/image1.jpg" alt="Image 1">
    </body></html>`,
			expected: PageData{
				URL:            "https://blog.boot.dev",
				H1:             "Test Title",
				FirstParagraph: "This is the first paragraph.",
				OutgoingLinks:  []string{"https://blog.boot.dev/link1"},
				ImageURLs:      []string{"https://blog.boot.dev/image1.jpg"},
			},
		},
		{
			name:     "fallback paragraph when no <main>",
			inputURL: "https://blog.boot.dev",
			inputBody: `
<html>
  <body>
    <h1>Title</h1>
    <p>Outside paragraph wins.</p>
    <a href="/x">x</a>
    <img src="/img.png">
  </body>
</html>`,
			expected: PageData{
				URL:            "https://blog.boot.dev",
				H1:             "Title",
				FirstParagraph: "Outside paragraph wins.",
				OutgoingLinks:  []string{"https://blog.boot.dev/x"},
				ImageURLs:      []string{"https://blog.boot.dev/img.png"},
			},
		},
		{
			name:     "malformed HTML still parsed; absolute link and image",
			inputURL: "https://blog.boot.dev",
			inputBody: `
<html body>
  <h1>Messy</h1>
  <a href="https://other.com/path">Other</a>
  <img src="https://cdn.boot.dev/banner.jpg">
</html body>`,
			expected: PageData{
				URL:            "https://blog.boot.dev",
				H1:             "Messy",
				FirstParagraph: "", // no <p> present
				OutgoingLinks:  []string{"https://other.com/path"},
				ImageURLs:      []string{"https://cdn.boot.dev/banner.jpg"},
			},
		},
		{
			name:     "no h1 and no paragraph",
			inputURL: "https://blog.boot.dev",
			inputBody: `
<html>
  <body>
    <a href="/only-link">Only link</a>
    <img src="/only.png">
  </body>
</html>`,
			expected: PageData{
				URL:            "https://blog.boot.dev",
				H1:             "",
				FirstParagraph: "",
				OutgoingLinks:  []string{"https://blog.boot.dev/only-link"},
				ImageURLs:      []string{"https://blog.boot.dev/only.png"},
			},
		},
		{
			name:     "multiple links and images preserve order",
			inputURL: "https://blog.boot.dev",
			inputBody: `
<html><body>
  <h1>t</h1>
  <main><p>p</p></main>
  <a href="/a1">a1</a>
  <a href="https://x.dev/a2">a2</a>
  <img src="/i1.png">
  <img src="https://x.dev/i2.png">
</body></html>`,
			expected: PageData{
				URL:            "https://blog.boot.dev",
				H1:             "t",
				FirstParagraph: "p",
				OutgoingLinks: []string{
					"https://blog.boot.dev/a1",
					"https://x.dev/a2",
				},
				ImageURLs: []string{
					"https://blog.boot.dev/i1.png",
					"https://x.dev/i2.png",
				},
			},
		},
		{
			name:     "invalid base URL → empty link/image slices",
			inputURL: `:\\invalidBaseURL`,
			inputBody: `
<html>
  <body>
    <h1>Title</h1>
    <p>Paragraph</p>
    <a href="/path">path</a>
    <img src="/logo.png">
  </body>
</html>`,
			expected: PageData{
				URL:            `:\\invalidBaseURL`,
				H1:             "Title",
				FirstParagraph: "Paragraph",
				OutgoingLinks:  nil,
				ImageURLs:      nil,
			},
		},
	}
	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pageData := extractPageData(tc.inputBody, tc.inputURL)

			if !reflect.DeepEqual(pageData, tc.expected) {
				t.Errorf("Test %v - %s FAIL: expected %v, got %v", i, tc.name, tc.expected, pageData)
			}
		})
	}
}
