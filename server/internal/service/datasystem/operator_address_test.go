package datasystem

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestStandardizeAddressAt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]struct {
			JSON map[string]any `json:"json"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		if body["0"].JSON["rawAddress"] != "A" || body["0"].JSON["force"] != true {
			t.Fatalf("request body: %+v", body)
		}
		_, _ = w.Write([]byte(`[{"result":{"data":{"json":{"ok":true,"stdAddress":"标准 A","fields":{"city":"上海市","room":"101室"}}}}}]`))
	}))
	defer server.Close()

	outputs, err := standardizeAddressAt(server.URL, "A")
	if err != nil {
		t.Fatalf("standardize: %v", err)
	}
	if outputs["std"] != "标准 A" || outputs["city"] != "上海市" || outputs["room"] != "101室" {
		t.Fatalf("outputs: %+v", outputs)
	}
}

func TestStandardizeAddressAtError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"result":{"data":{"json":{"ok":false,"error":"地址为空"}}}}]`))
	}))
	defer server.Close()

	if _, err := standardizeAddressAt(server.URL, "A"); err == nil {
		t.Fatal("ok=false 应返回错误")
	}
}
