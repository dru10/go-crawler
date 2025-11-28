package gocrawler

import "testing"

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
