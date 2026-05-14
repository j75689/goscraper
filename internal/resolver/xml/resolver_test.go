package xml

import (
	"testing"

	"github.com/j75689/goscraper/internal/config"
)

func TestXMLResolver_Resolve(t *testing.T) {
	resolver := &XMLResolver{}

	xmlBytes := []byte(`
		<catalog>
			<book id="bk101">
				<author>Gambardella, Matthew</author>
				<title>XML Developer's Guide</title>
				<price>44.95</price>
			</book>
		</catalog>
	`)

	fields := []config.FieldConfig{
		{Name: "author", Selector: "//book/author"},
		{Name: "book_id", Selector: "//book/@id"},
		{Name: "missing", Selector: "//book/genre"},
	}

	task := config.TaskConfig{Fields: fields}

	res, err := resolver.Resolve(xmlBytes, task)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(res) == 0 {
		t.Fatalf("Expected results, got 0")
	}

	item := res[0]

	if item["author"] != "Gambardella, Matthew" {
		t.Errorf("Expected 'Gambardella, Matthew', got %v", item["author"])
	}
	if item["book_id"] != "bk101" {
		t.Errorf("Expected 'bk101', got %v", item["book_id"])
	}
	if item["missing"] != nil {
		t.Errorf("Expected missing to be nil, got %v", item["missing"])
	}
}
