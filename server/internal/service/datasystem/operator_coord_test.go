package datasystem

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
)

func TestCoordinateTransformCallsCoordTransAPI(t *testing.T) {
	var requests []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/coordinates/transform" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		requests = append(requests, body)
		source := body["source"].(map[string]any)
		coordinate := source["coordinate"].(map[string]any)
		if source["crs"] == "WGS84" {
			lon, lat := coordinate["longitude"].(float64), coordinate["latitude"].(float64)
			if math.Abs(lon-121.34925269705) > 1e-8 || math.Abs(lat-31.15387974985) > 1e-8 {
				t.Fatalf("unexpected lon/lat: %v %v", lon, lat)
			}
			_, _ = w.Write([]byte(`{"code":0,"msg":"success","data":{"target":{"crs":{"crs":"SH2000"},"coordinate":{"x":-11241.3047,"y":-9038.1741}}}}`))
			return
		}
		x, y := coordinate["x"].(float64), coordinate["y"].(float64)
		if math.Abs(x+11241.3047) > 1e-4 || math.Abs(y+9038.1741) > 1e-4 {
			t.Fatalf("unexpected x/y: %v %v", x, y)
		}
		_, _ = w.Write([]byte(`{"code":0,"msg":"success","data":{"target":{"crs":{"crs":"WGS84"},"coordinate":{"longitude":121.34925269705,"latitude":31.15387974985}}}}`))
	}))
	defer server.Close()

	out, err := transformCoordinateAt(server.URL, "WGS84", "SH2000", 121.34925269705, 31.15387974985)
	if err != nil {
		t.Fatal(err)
	}
	x, _ := strconv.ParseFloat(out["x"], 64)
	y, _ := strconv.ParseFloat(out["y"], 64)
	if math.Hypot(x+11241.3047, y+9038.1741) > 0.01 {
		t.Fatalf("WGS84→SH2000 mismatch: %+v", out)
	}
	back, err := transformCoordinateAt(server.URL, "SH2000", "WGS84", -11241.3047, -9038.1741)
	if err != nil {
		t.Fatal(err)
	}
	lon, _ := strconv.ParseFloat(back["x"], 64)
	lat, _ := strconv.ParseFloat(back["y"], 64)
	if math.Abs(lon-121.34925269705) > 1e-7 || math.Abs(lat-31.15387974985) > 1e-7 {
		t.Fatalf("SH2000→WGS84 mismatch: %+v", back)
	}
	if len(requests) != 2 {
		t.Fatalf("expected 2 requests, got %d", len(requests))
	}
}

func TestCoordinateTransformEmptyAndInvalid(t *testing.T) {
	out, err := transformCoordinate(map[string]string{"x": "", "y": ""}, map[string]string{"from": "WGS84", "to": "SH2000"})
	if err != nil || len(out) != 0 {
		t.Fatalf("empty input should return empty: %+v %v", out, err)
	}
	if _, err = transformCoordinate(map[string]string{"x": "abc", "y": "31"}, map[string]string{"from": "WGS84", "to": "SH2000"}); err == nil {
		t.Fatal("invalid input should fail")
	}
	if _, err = transformCoordinate(map[string]string{"x": "1", "y": "2"}, map[string]string{"from": "FOO", "to": "WGS84"}); err == nil {
		t.Fatal("unknown crs should fail")
	}
}

func TestCoordinateTransformServiceError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":40002,"msg":"纬度超出范围"}`))
	}))
	defer server.Close()
	if _, err := transformCoordinateAt(server.URL, "WGS84", "SH2000", 999, 31); err == nil {
		t.Fatal("service error should be returned")
	}
}
