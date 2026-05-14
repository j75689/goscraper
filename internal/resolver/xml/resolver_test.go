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

func TestXMLResolver_ResolveList(t *testing.T) {
	resolver := &XMLResolver{}

	xmlBytes := []byte(`
		<catalog>
			<book id="bk101"><author>Gambardella, Matthew</author><title>XML Developer's Guide</title></book>
			<book id="bk102"><author>Ralls, Kim</author><title>Midnight Rain</title></book>
			<book id="bk103"><author>Corets, Eva</author><title>Maeve Ascendant</title></book>
		</catalog>
	`)

	task := config.TaskConfig{
		ListSelector: "//book",
		Fields: []config.FieldConfig{
			{Name: "author", Selector: "author"},
			{Name: "book_id", Selector: "@id"},
			{Name: "missing", Selector: "genre"},
		},
	}

	res, err := resolver.Resolve(xmlBytes, task)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	if len(res) != 3 {
		t.Fatalf("Expected 3 items, got %d", len(res))
	}
	if res[0]["author"] != "Gambardella, Matthew" {
		t.Errorf("Expected 'Gambardella, Matthew', got %v", res[0]["author"])
	}
	if res[1]["book_id"] != "bk102" {
		t.Errorf("Expected 'bk102', got %v", res[1]["book_id"])
	}
	if res[2]["author"] != "Corets, Eva" {
		t.Errorf("Expected 'Corets, Eva', got %v", res[2]["author"])
	}
	if res[0]["missing"] != nil {
		t.Errorf("Expected missing to be nil, got %v", res[0]["missing"])
	}
}
