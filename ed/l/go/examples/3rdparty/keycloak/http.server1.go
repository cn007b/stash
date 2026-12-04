// @see: ed/sh/docker/examples.keycloak.sh
// @see: ed/l/go/examples/3rdparty/keycloak/http.server2.go
// @example:
// cd ed/l/go/examples/3rdparty/keycloak
// go run http.server1.go
// go run http.server2.go
//
// curl -s "http://localhost:8081/health"
// curl -s "http://localhost:8081/checkServer2WithoutAuth"
// curl -s "http://localhost:8081/keycloak/getToken" | jq
// curl -s "http://localhost:8081/keycloak/getRefreshToken?rt=$rt" | jq
// curl -s "http://localhost:8081/checkServer2WithAuth?t=$t"

package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	KEY_CLOAK_BASE_URL      = "http://localhost:8080"
	KEY_CLOAK_REALM         = "Test2"
	KEY_CLOAK_CLIENT_ID     = "Test3"
	KEY_CLOAK_CLIENT_SECRET = "SwgupCLMrcQLK1XfZZSpGCAqkaurVYTEpzPHkqkFoNR61qlxTrQnM8eZDUvaLWMPgssKqGHHbaRjMnUHDY52JD"
)

var (
	c = &http.Client{Timeout: 10 * time.Second}
)

func main() {
	http.HandleFunc("/health", health)
	http.HandleFunc("/checkServer2WithoutAuth", checkServer2WithoutAuth)
	http.HandleFunc("/checkServer2WithAuth", checkServer2WithAuth)
	http.HandleFunc("/keycloak/getToken", getKeyCloakToken)
	http.HandleFunc("/keycloak/getRefreshToken", getKeyCloakRefreshToken)

	_ = http.ListenAndServe(":8081", nil)
}

func s(w http.ResponseWriter, okFormat string, errFormat string, a ...any) {
	if okFormat != "" {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(fmt.Sprintf(`{"status": "ok", "data": `+okFormat+`}`, a...)))
		return
	}

	_, _ = w.Write([]byte(fmt.Sprintf(`{"status": "error", "data": `+errFormat+`}`, a...)))
}

func health(w http.ResponseWriter, r *http.Request) {
	s(w, `"Server 1 works."`, "")
}

func checkServer2WithoutAuth(w http.ResponseWriter, r *http.Request) {
	checkServer2(w, "", "health")
}

func checkServer2WithAuth(w http.ResponseWriter, r *http.Request) {
	t, ok := r.URL.Query()["t"]
	if len(t) == 0 || !ok {
		s(w, "", `"query parameter 't' is required"`)
		return
	}

	checkServer2(w, t[0], "healthWithAuth")
}

func checkServer2(w http.ResponseWriter, token string, endpoint string) {
	req, err := http.NewRequest(http.MethodGet, "http://localhost:8082/"+endpoint, nil)
	if err != nil {
		s(w, "", `"failed to get response from Server 2, err: %v"`, err)
		return
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := c.Do(req)
	if err != nil {
		s(w, "", `"failed to get response from Server 2, err: %v"`, err)
		return
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		s(w, "", `"failed to read response from Server 2, err: %v"`, err)
		return
	}

	s(w, "%s", "", body)
}

func getKeyCloakToken(w http.ResponseWriter, r *http.Request) {
	form := url.Values{}
	form.Set("grant_type", "client_credentials")

	getKeyCloakTokens(w, r, form)
}

func getKeyCloakRefreshToken(w http.ResponseWriter, r *http.Request) {
	rt, ok := r.URL.Query()["rt"]
	if len(rt) == 0 || !ok {
		s(w, "", `"query parameter 'rt' is required"`)
		return
	}

	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", rt[0])

	getKeyCloakTokens(w, r, form)
}

func getKeyCloakTokens(w http.ResponseWriter, r *http.Request, form url.Values) {
	u := fmt.Sprintf("%s/realms/%s/protocol/openid-connect/token", KEY_CLOAK_BASE_URL, KEY_CLOAK_REALM)
	req, err := http.NewRequest(http.MethodPost, u, strings.NewReader(form.Encode()))
	if err != nil {
		s(w, "", "failed to create request, err: %v", err)
		return
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(url.QueryEscape(KEY_CLOAK_CLIENT_ID), url.QueryEscape(KEY_CLOAK_CLIENT_SECRET))

	res, err := c.Do(req)
	if err != nil {
		s(w, "", "failed to exec request, err: %v", err)
		return
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		s(w, "", "failed to read response, err: %v", err)
		return
	}

	s(w, "%s", "", body)
	/*
		Response should look like this:
		{
		    "status": "ok",
		    "data":
		    {
		        "access_token": "eyJhbGciOiJ...",
		        "expires_in": 300,
		        "refresh_expires_in": 1800,
		        "refresh_token": "eyJhbGciOi...",
		        "token_type": "Bearer",
		        "not-before-policy": 0,
		        "session_state": "aJGcl51jO1rQEHNO4hcCMCqo",
		        "scope": "profile email"
		    }
		}
	*/
}
