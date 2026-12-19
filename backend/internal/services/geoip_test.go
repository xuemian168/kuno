package services

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func withInternetData(t *testing.T, handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	saved := internetDataBaseURL
	internetDataBaseURL = server.URL + "/"
	t.Cleanup(func() { internetDataBaseURL = saved })
	t.Setenv("GEOIP_PROVIDER", "internetdata")
}

func TestGetGeoIPInternetDataWithoutKey(t *testing.T) {
	withInternetData(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/3.80.0.1" || r.Header.Get("Authorization") != "" {
			t.Errorf("unexpected request %q, Authorization %q", r.URL.Path, r.Header.Get("Authorization"))
		}
		w.Write([]byte(`{"ip":"3.80.0.1","location":{"country":"US","country_name":"United States"}}`))
	})
	got := GetGeoIP("3.80.0.1")
	if got != (GeoIPInfo{Country: "US", Region: "Unknown", City: "Unknown"}) {
		t.Errorf("got %+v", got)
	}
}

func TestGetGeoIPInternetDataWithKey(t *testing.T) {
	withInternetData(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("Authorization %q", r.Header.Get("Authorization"))
		}
		w.Write([]byte(`{"ip":"8.8.8.8","location":{"country":"US","region":"California","city":"Mountain View"}}`))
	})
	t.Setenv("INTERNETDATA_API_KEY", "test-key")
	got := GetGeoIP("8.8.8.8")
	if got != (GeoIPInfo{Country: "US", Region: "California", City: "Mountain View"}) {
		t.Errorf("got %+v", got)
	}
}

func TestGetGeoIPInternetDataError(t *testing.T) {
	withInternetData(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"invalid API key"}`))
	})
	got := GetGeoIP("8.8.8.8")
	if got != (GeoIPInfo{Country: "Unknown", Region: "Unknown", City: "Unknown"}) {
		t.Errorf("got %+v", got)
	}
}
