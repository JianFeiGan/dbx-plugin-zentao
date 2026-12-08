package zentao

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchFileRejectsArbitrarySameOriginPaths(t *testing.T) {
	var requests int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "image/png")
		io.WriteString(w, "png")
	}))
	defer server.Close()
	client, err := NewClientFromURL(server.URL, Config{})
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{Client: client, Config: Config{}}
	for _, path := range []string{
		"",
		"relative.png",
		"/pro/bug-resolve-1.html",
		"/pro/index.php?m=bug&f=resolve&id=1",
		"/pro/bug-view-2001.json",
		"/pro/../etc/passwd",
		// 查询串/片段里带 .png 不能骗过扩展名校验
		"/pro/bug-resolve-1.html?x=.png",
		"/pro/index.php#x.png",
		"/pro/x.png?q=1",
		// 协议相对与绝对地址不能带出站
		"//evil.example/x.png",
		"https://evil.example/x.png",
		// 编码后的 .. 也要拦
		"/pro/%2e%2e/x.png",
	} {
		if _, _, err := session.FetchFile(context.Background(), path); err == nil {
			t.Fatalf("path %q should be rejected", path)
		}
	}
	if requests != 0 {
		t.Fatalf("rejected paths still issued %d request(s)", requests)
	}
}

func TestFetchFileAcceptsAttachmentImages(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		io.WriteString(w, "png")
	}))
	defer server.Close()
	client, err := NewClientFromURL(server.URL, Config{})
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{Client: client, Config: Config{}}
	encoded, contentType, err := session.FetchFile(context.Background(), "/pro/file-read-1.png")
	if err != nil {
		t.Fatalf("%v", err)
	}
	if encoded == "" || contentType != "image/png" {
		t.Fatalf("encoded=%q contentType=%q", encoded, contentType)
	}
}

func TestFetchFileRejectsNonImageResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, "<html></html>")
	}))
	defer server.Close()
	client, err := NewClientFromURL(server.URL, Config{})
	if err != nil {
		t.Fatal(err)
	}
	session := &Session{Client: client, Config: Config{}}
	if _, _, err := session.FetchFile(context.Background(), "/pro/upload.png"); err == nil {
		t.Fatal("non-image response should be rejected")
	}
}

func TestClientRejectsCrossHostRedirect(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "should not be reached")
	}))
	defer target.Close()
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/secret", http.StatusFound)
	}))
	defer redirector.Close()
	client, err := NewClientFromURL(redirector.URL, Config{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Get(context.Background(), "my-profile.json"); err == nil || !strings.Contains(err.Error(), "跨站跳转") {
		t.Fatalf("cross-host redirect should be rejected, got %v", err)
	}
}
