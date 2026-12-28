package wb_pars

import (
	"strings"
	"testing"
)

func TestCard(t *testing.T) {
	id, err := productID("https://www.wildberries.ru/catalog/123/detail.aspx")
	if err != nil || id != 123 {
		t.Fatal(id, err)
	}
	if _, err = decodeCard(strings.NewReader("{}"), id); err == nil {
		t.Fatal("empty catalog accepted")
	}
	p, err := decodeCard(strings.NewReader(`{"data":{"products":[{"name":"Book","salePriceU":12345}]}}`), id)
	if err != nil || p.Name != "Book" || p.Price[0].Price != "123.45" {
		t.Fatal(p, err)
	}
}
