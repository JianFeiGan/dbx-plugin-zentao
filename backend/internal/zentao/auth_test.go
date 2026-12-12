package zentao

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func profileBody() string {
	return `{"status":"success","data":"{\"user\":{\"id\":\"410\",\"account\":\"demo-user\",\"realname\":\"示例用户\",\"password\":\"leak\"}}","md5":"x"}`
}

// numericProfileBody mirrors instances that encode user.id as a JSON number.
func numericProfileBody() string {
	return `{"status":"success","data":"{\"user\":{\"id\":410,\"account\":\"demo-user\",\"realname\":\"示例用户\"}}","md5":"x"}`
}

func TestValidateCookieMode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Cookie"), "test-sid") {
			http.Error(w, "no cookie", http.StatusUnauthorized)
			return
		}
		if r.URL.Path != "/my-profile.json" {
			t.Errorf("path = %s", r.URL.Path)
		}
		io.WriteString(w, profileBody())
	}))
	defer server.Close()

	client, err := NewClientFromURL(server.URL, Config{AuthMode: "cookie", SessionCookie: "test-sid"})
	if err != nil {
		t.Fatal(err)
	}
	user, err := client.Validate(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if user.Account != "demo-user" || user.RealName != "示例用户" || user.ID != "410" {
		t.Fatalf("%+v", user)
	}
}

func TestValidateNumericUserID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, numericProfileBody())
	}))
	defer server.Close()

	client, err := NewClientFromURL(server.URL, Config{AuthMode: "cookie", SessionCookie: "test-sid"})
	if err != nil {
		t.Fatal(err)
	}
	user, err := client.Validate(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if user.Account != "demo-user" || user.ID != "410" {
		t.Fatalf("%+v", user)
	}
	encoded, err := json.Marshal(user)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"id":"410"`) {
		t.Fatalf("id must stay a JSON string: %s", encoded)
	}
}

func TestValidateNumericAccountAndRealName(t *testing.T) {
	// 数字样文本被实例编码成 JSON 数字时，account / realname 与 id 同样要能解析。
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"status":"success","data":"{\"user\":{\"id\":410,\"account\":10086,\"realname\":2024}}","md5":"x"}`)
	}))
	defer server.Close()

	client, err := NewClientFromURL(server.URL, Config{AuthMode: "cookie", SessionCookie: "test-sid"})
	if err != nil {
		t.Fatal(err)
	}
	user, err := client.Validate(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != "410" || user.Account != "10086" || user.RealName != "2024" {
		t.Fatalf("%+v", user)
	}
	encoded, err := json.Marshal(user)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(encoded), `"account":"10086"`) || !strings.Contains(string(encoded), `"realname":"2024"`) {
		t.Fatalf("account/realname must stay JSON strings: %s", encoded)
	}
}

func TestValidateExpiredCookie(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `<html><script>self.location='/pro/user-login-x.html'</script>`)
	}))
	defer server.Close()

	client, _ := NewClientFromURL(server.URL, Config{AuthMode: "cookie", SessionCookie: "old"})
	if _, err := client.Validate(context.Background()); !errors.Is(err, ErrLoginRequired) {
		t.Fatalf("want ErrLoginRequired, got %v", err)
	}
}

func TestLoginPasswordMode(t *testing.T) {
	var posted string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user-login.json":
			if r.Method == http.MethodPost {
				body, _ := io.ReadAll(r.Body)
				posted = string(body)
				io.WriteString(w, `<html><script>parent.location.href='/pro/'</script>`)
				return
			}
			io.WriteString(w, `{"status":"success","data":"{\"rand\":\"1596503922\"}"}`)
		case "/my-profile.json":
			if posted == "" {
				io.WriteString(w, `<html><script>self.location='/pro/user-login-x.html'</script>`)
				return
			}
			io.WriteString(w, profileBody())
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	client, _ := NewClientFromURL(server.URL, Config{AuthMode: "password", Username: "qa", Password: "secret"})
	user, err := client.Login(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if user.Account != "demo-user" {
		t.Fatalf("%+v", user)
	}
	if !strings.Contains(posted, "account=qa") {
		t.Fatalf("posted=%s", posted)
	}
	want := "password=" + md5Hex(md5Hex("secret")+"1596503922")
	if !strings.Contains(posted, want) {
		t.Fatalf("posted=%s want %s", posted, want)
	}
}

func TestValidateCookieModeNoCookie(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Cookie"), "test-sid") {
			io.WriteString(w, `<html>user-login</html>`)
			return
		}
		io.WriteString(w, profileBody())
	}))
	defer server.Close()

	client, _ := NewClientFromURL(server.URL, Config{AuthMode: "cookie"})
	if _, err := client.Validate(context.Background()); !errors.Is(err, ErrLoginRequired) {
		t.Fatalf("want ErrLoginRequired, got %v", err)
	}
}

func TestCookieSupportsPastedPair(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Cookie"), "zentaosid=full-value") {
			http.Error(w, "bad cookie "+r.Header.Get("Cookie"), http.StatusUnauthorized)
			return
		}
		io.WriteString(w, profileBody())
	}))
	defer server.Close()

	client, _ := NewClientFromURL(server.URL, Config{AuthMode: "cookie", SessionCookie: "zentaosid=full-value"})
	if _, err := client.Validate(context.Background()); err != nil {
		t.Fatalf("pasted pair rejected: %v", err)
	}
}
