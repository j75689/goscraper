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

	task := config.TaskConfig{Fields: fields}

	res, err := resolver.Resolve(htmlBytes, task)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(res) == 0 {
		t.Fatalf("Expected results, got 0")
	}

	item := res[0]

	if item["title"] != "Hello Go" {
		t.Errorf("Expected 'Hello Go', got %v", item["title"])
	}
	if item["link_text"] != "Click Here" {
		t.Errorf("Expected 'Click Here', got %v", item["link_text"])
	}
	if item["link_href"] != "/link" {
		t.Errorf("Expected '/link', got %v", item["link_href"])
	}
	if item["missing"] != nil {
		t.Errorf("Expected missing to be nil, got %v", item["missing"])
	}
}

func TestHTMLResolver_ResolveList(t *testing.T) {
	resolver := &HTMLResolver{}

	htmlBytes := []byte(`
		<html>
			<body>
				<ul>
					<li class="item"><span class="name">Apple</span><span class="price">1.5</span></li>
					<li class="item"><span class="name">Banana</span><span class="price">0.5</span></li>
					<li class="item"><span class="name">Cherry</span><span class="price">3.0</span></li>
				</ul>
			</body>
		</html>
	`)

	task := config.TaskConfig{
		ListSelector: "li.item",
		Fields: []config.FieldConfig{
			{Name: "name", Selector: ".name"},
			{Name: "price", Selector: ".price"},
			{Name: "missing", Selector: ".qty"},
		},
	}

	res, err := resolver.Resolve(htmlBytes, task)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(res) != 3 {
		t.Fatalf("Expected 3 items, got %d", len(res))
	}
	if res[0]["name"] != "Apple" {
		t.Errorf("Expected 'Apple', got %v", res[0]["name"])
	}
	if res[1]["name"] != "Banana" {
		t.Errorf("Expected 'Banana', got %v", res[1]["name"])
	}
	if res[2]["name"] != "Cherry" {
		t.Errorf("Expected 'Cherry', got %v", res[2]["name"])
	}
	if res[0]["missing"] != nil {
		t.Errorf("Expected missing to be nil, got %v", res[0]["missing"])
	}
}
