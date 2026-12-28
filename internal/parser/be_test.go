package parser_test

import (
	"os"
	"testing"

	"github.com/adambenhassen/autoscout24-mcp/internal/parser"
)

// Belgian fixtures (autoscout24.be, /nl/ locale). Relative URLs on .be already
// carry the locale prefix, so the bare host is the correct base.
const beBase = "https://www.autoscout24.be"

func TestParseSearchBelgium(t *testing.T) {
	html, err := os.ReadFile("testdata/be_search_page.html")
	if err != nil {
		t.Fatal(err)
	}
	res, err := parser.ParseSearch(html, beBase)
	if err != nil {
		t.Fatal(err)
	}
	if res.TotalCount != 6 || len(res.Listings) != 6 {
		t.Fatalf("bad counts: total=%d n=%d", res.TotalCount, len(res.Listings))
	}
	l := res.Listings[0]
	if l.ID != "3815ea46-539d-4406-b3c5-a09481af8775" || l.PriceEUR != 41990 || l.PriceRating != "fair-price" {
		t.Fatalf("bad first listing: %+v", l)
	}
	want := "https://www.autoscout24.be/nl/aanbod/kia-ev3-81-4-kwh-gt-line-leverbaar-januari-elektrisch-zwart-cat_ma39mo76880-3815ea46-539d-4406-b3c5-a09481af8775"
	if l.URL != want {
		t.Fatalf("bad url: %s", l.URL)
	}
	if l.Fuel != "Elektrisch" || l.Location != "2800 Mechelen, BE" || l.SellerType != "dealer" {
		t.Fatalf("bad specs: %+v", l)
	}
}

func TestParseListingBelgium(t *testing.T) {
	html, err := os.ReadFile("testdata/be_listing_page.html")
	if err != nil {
		t.Fatal(err)
	}
	d, err := parser.ParseListing(html, beBase)
	if err != nil {
		t.Fatal(err)
	}
	if d.ID != "3815ea46-539d-4406-b3c5-a09481af8775" || d.PriceEUR != 41990 || d.MarketMedianEUR != 41500 {
		t.Fatalf("bad id/price: %+v", d.Listing)
	}
	if d.MileageKM != 15 || d.FirstReg != "2026-12-01" || d.PowerKW != 150 {
		t.Fatalf("bad numbers: %+v", d.Listing)
	}
	if d.Gearbox != "Automatisch" || d.BodyType != "Berline" || len(d.Images) != 22 {
		t.Fatalf("bad specs: %+v", d)
	}
	if d.Seller.Name != "KIA Vermant Used Car" || d.Seller.DealerID != "17880262" {
		t.Fatalf("bad seller: %+v", d.Seller)
	}
}

func TestParseDealerBelgium(t *testing.T) {
	html, err := os.ReadFile("testdata/be_dealer_page.html")
	if err != nil {
		t.Fatal(err)
	}
	d, err := parser.ParseDealer(html, beBase)
	if err != nil {
		t.Fatal(err)
	}
	if d.ID != "17880262" || d.Name != "KIA Vermant Used Car" || d.Rating != 4.66 {
		t.Fatalf("bad dealer: %+v", d)
	}
	if d.TotalCount != 44 || len(d.Listings) != 20 {
		t.Fatalf("bad listings: total=%d n=%d", d.TotalCount, len(d.Listings))
	}
}
