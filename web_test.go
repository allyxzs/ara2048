package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAPI(t *testing.T) {
	srv := httptest.NewServer(Handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["agente"] != "ara2048" || health["porta"] != float64(20480) || health["ok"] != true {
		t.Fatalf("bad health %+v", health)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var demo Result
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	resp.Body.Close()
	if len(demo.Items) != 6 {
		t.Fatalf("demo items %d", len(demo.Items))
	}
	resp, _ = http.Get(srv.URL + "/")
	buf := make([]byte, 200000)
	m, _ := resp.Body.Read(buf)
	resp.Body.Close()
	if !strings.Contains(string(buf[:m]), `data-lang="es"`) {
		t.Fatal("page missing ES selector")
	}
	body := `{"items":[{"name":"T", "accuracy": 70, "robustness": 70, "speed": 70, "cost_efficiency": 70}]}`
	resp, _ = http.Post(srv.URL+"/api/evaluate", "application/json", strings.NewReader(body))
	if resp.StatusCode != 200 {
		t.Fatalf("POST status %d", resp.StatusCode)
	}
	resp.Body.Close()
	resp, _ = http.Post(srv.URL+"/api/evaluate", "application/json", strings.NewReader("{}"))
	if resp.StatusCode != 400 {
		t.Fatalf("bad POST status %d", resp.StatusCode)
	}
	resp.Body.Close()
}
