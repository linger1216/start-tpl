package datasystem

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGeocodeAt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("query"); got != "A" {
			t.Fatalf("query: %q", got)
		}
		if r.URL.Query().Get("region") != "310112" || r.URL.Query().Get("onemap-mapkey") != "k" {
			t.Fatalf("params: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"status":0,"result":[{"name":"景舒苑八村38号","location":{"lng":121.48569894,"lat":31.07376264},"point_x":1770.495,"point_y":-17926.379}]}`))
	}))
	defer server.Close()

	outputs, err := geocodeAt(server.URL+"/search", "310112", "k", "A")
	if err != nil {
		t.Fatalf("geocode: %v", err)
	}
	if outputs["lng"] != "121.485699" || outputs["lat"] != "31.073763" || outputs["x2000"] != "1770.495" || outputs["y2000"] != "-17926.379" {
		t.Fatalf("outputs: %+v", outputs)
	}
	if !strings.Contains(outputs["name"], "景舒苑") {
		t.Fatalf("name: %q", outputs["name"])
	}
}

func TestGeocodeAtNoResult(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"status":0,"result":[]}`))
	}))
	defer server.Close()

	outputs, err := geocodeAt(server.URL, "", "", "A")
	if err != nil || len(outputs) != 0 {
		t.Fatalf("want empty, got %+v %v", outputs, err)
	}
}
