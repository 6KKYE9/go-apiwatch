package watch

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()

	r := Check(srv.URL, 5*time.Second)
	if !r.OK() {
		t.Fatal("200 应是 OK")
	}
	if r.StatusCode != 200 {
		t.Fatalf("状态码应为 200")
	}
}

func TestCheckError(t *testing.T) {
	// 一个几乎肯定连不上的地址
	r := Check("http://127.0.0.1:19999", 500*time.Millisecond)
	if r.OK() {
		t.Fatal("连不上的不该 OK")
	}
	if r.Error == "" {
		t.Fatal("应有错误信息")
	}
}

func TestCheckAll(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()

	results := CheckAll([]string{srv.URL, srv.URL}, 5*time.Second)
	if len(results) != 2 {
		t.Fatalf("应有 2 个结果")
	}
	for _, r := range results {
		if !r.OK() {
			t.Fatal("两个都应 OK")
		}
	}
}

func TestSummarize(t *testing.T) {
	results := []Result{
		{URL: "a", StatusCode: 200},
		{URL: "b", StatusCode: 500},
		{URL: "c", StatusCode: 200},
	}
	s := Summarize(results)
	if s.Total != 3 {
		t.Fatalf("total 应为 3")
	}
	if s.OK != 2 {
		t.Fatalf("ok 应为 2")
	}
	if s.Fail != 1 {
		t.Fatalf("fail 应为 1")
	}
}
