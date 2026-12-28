package as24_test

import (
	"context"
	"testing"

	"github.com/adambenhassen/autoscout24-mcp/internal/as24"
)

const beGUID = "3815ea46-539d-4406-b3c5-a09481af8775"

func TestBuildSearchURLBelgium(t *testing.T) {
	cases := []struct {
		market string
		p      as24.SearchParams
		want   string
	}{
		{"be-nl", as24.SearchParams{Make: "Kia", Model: "EV3", Fuel: "E", Zip: "2500", ZipRadiusKM: 50},
			"https://www.autoscout24.be/nl/lst/kia/ev3?fuel=E&zip=2500&zipr=50"},
		{"be-fr", as24.SearchParams{Make: "Kia"}, "https://www.autoscout24.be/fr/lst/kia"},
		{"be-nl", as24.SearchParams{}, "https://www.autoscout24.be/nl/lst"},
	}
	for _, tc := range cases {
		if got := as24.BuildSearchURL(tc.market, tc.p); got != tc.want {
			t.Errorf("%s: got  %s\nwant %s", tc.market, got, tc.want)
		}
	}
}

func TestSearchBelgiumFixture(t *testing.T) {
	url := "https://www.autoscout24.be/nl/lst/kia/ev3?fuel=E&zip=2500&zipr=50"
	f := &stubFetcher{pages: map[string]string{url: "../parser/testdata/be_search_page.html"}}
	res, err := as24.New(f, "be-nl").Search(context.Background(),
		as24.SearchParams{Make: "Kia", Model: "EV3", Fuel: "E", Zip: "2500", ZipRadiusKM: 50})
	if err != nil {
		t.Fatal(err)
	}
	if res.TotalCount != 6 || len(res.Listings) != 6 {
		t.Fatalf("bad result: %d/%d", res.TotalCount, len(res.Listings))
	}
}

func TestListingByIDBelgium(t *testing.T) {
	cases := map[string]string{
		"be-nl": "https://www.autoscout24.be/nl/aanbod/" + beGUID,
		"be-fr": "https://www.autoscout24.be/fr/offres/" + beGUID,
	}
	for market, url := range cases {
		f := &stubFetcher{pages: map[string]string{url: "../parser/testdata/be_listing_page.html"}}
		d, err := as24.New(f, market).Listing(context.Background(), beGUID)
		if err != nil {
			t.Fatalf("%s: %v (requested %v)", market, err, f.urls)
		}
		if d.ID != beGUID {
			t.Fatalf("%s: bad id %q", market, d.ID)
		}
	}
}

func TestListingByURLBelgium(t *testing.T) {
	url := "https://www.autoscout24.be/nl/aanbod/kia-ev3-81-4-kwh-gt-line-leverbaar-januari-elektrisch-zwart-cat_ma39mo76880-" + beGUID
	f := &stubFetcher{pages: map[string]string{url: "../parser/testdata/be_listing_page.html"}}
	// A full .be URL is accepted from any configured market.
	if _, err := as24.New(f, "de").Listing(context.Background(), url); err != nil {
		t.Fatal(err)
	}
}

func TestDealerBySlugBelgium(t *testing.T) {
	cases := map[string]string{
		"be-nl": "https://www.autoscout24.be/nl/verkopers/kia-vermant-used-car",
		"be-fr": "https://www.autoscout24.be/fr/professional/kia-vermant-used-car",
	}
	for market, url := range cases {
		f := &stubFetcher{pages: map[string]string{url: "../parser/testdata/be_dealer_page.html"}}
		d, err := as24.New(f, market).Dealer(context.Background(), "kia-vermant-used-car")
		if err != nil {
			t.Fatalf("%s: %v (requested %v)", market, err, f.urls)
		}
		if d.Name != "KIA Vermant Used Car" {
			t.Fatalf("%s: bad name %q", market, d.Name)
		}
	}
}
