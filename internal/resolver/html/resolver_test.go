package html

import (
	"testing"

	"github.com/j75689/goscraper/internal/config"
)

func TestHTMLResolver_Resolve(t *testing.T) {
	resolver := &HTMLResolver{}
	
	htmlBytes := []byte(`
		<html>
			<body>
				<h1 class="title">Hello Go</h1>
				<a href="/link" id="link-id">Click Here</a>
				<div class="empty"></div>
			</body>
		</html>
	`)

	fields := []config.FieldConfig{
		{Name: "title", Selector: "h1.title"},
		{Name: "link_text", Selector: "a#link-id"},
		{Name: "link_href", Selector: "a", Attr: "href"},
		{Name: "missing", Selector: "h2"},
	}

	res, err := resolver.Resolve(htmlBytes, fields)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if res["title"] != "Hello Go" {
		t.Errorf("Expected 'Hello Go', got %v", res["title"])
	}
	if res["link_text"] != "Click Here" {
		t.Errorf("Expected 'Click Here', got %v", res["link_text"])
	}
	if res["link_href"] != "/link" {
		t.Errorf("Expected '/link', got %v", res["link_href"])
	}
	if res["missing"] != nil {
		t.Errorf("Expected missing to be nil, got %v", res["missing"])
	}
}
