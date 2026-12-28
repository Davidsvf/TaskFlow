//go:build e2e

package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"
)

type tokenPairResponse struct {
	AccessToken  string `json:"AccessToken"`
	RefreshToken string `json:"RefreshToken"`
	User         struct {
		ID string `json:"ID"`
	} `json:"User"`
}

type idResponse struct {
	ID string `json:"ID"`
}

func baseURL() string {
	if v := os.Getenv("TEST_BASE_URL"); v != "" {
		return v
	}
	return "http://localhost:8080"
}

func doReq(t *testing.T, client *http.Client, method, path, token string, body any) *http.Response {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("erro ao codificar body: %v", err)
		}
	}

	req, err := http.NewRequest(method, baseURL()+path, &buf)
	if err != nil {
		t.Fatalf("erro ao criar request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("erro ao executar %s %s: %v", method, path, err)
	}
	return resp
}

func TestE2E_RegisterLoginProjectTaskRefreshLogout(t *testing.T) {
	client := &http.Client{Timeout: 10 * time.Second}
	email := fmt.Sprintf("e2e+%d@taskflow.local", time.Now().UnixNano())
	password := "StrongPass123!"

	// Registo
	regResp := doReq(t, client, http.MethodPost, "/api/v1/auth/register", "", map[string]any{
		"name":     "Utilizador E2E",
		"email":    email,
		"password": password,
	})
	regResp.Body.Close()
	if regResp.StatusCode != http.StatusCreated {
		t.Fatalf("esperava 201 no registo, recebi %d", regResp.StatusCode)
	}

	// Login
	loginResp := doReq(t, client, http.MethodPost, "/api/v1/auth/login", "", map[string]any{
		"email":    email,
		"password": password,
	})
	defer loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("esperava 200 no login, recebi %d", loginResp.StatusCode)
	}

	var auth tokenPairResponse
	if err := json.NewDecoder(loginResp.Body).Decode(&auth); err != nil {
		t.Fatalf("erro ao decodificar tokens: %v", err)
	}

	// Projeto
	projResp := doReq(t, client, http.MethodPost, "/api/v1/projects", auth.AccessToken, map[string]any{
		"name":        "Projeto E2E",
		"description": "Fluxo completo",
	})
	defer projResp.Body.Close()
	if projResp.StatusCode != http.StatusCreated {
		t.Fatalf("esperava 201 ao criar projeto, recebi %d", projResp.StatusCode)
	}

	var proj idResponse
	if err := json.NewDecoder(projResp.Body).Decode(&proj); err != nil {
		t.Fatalf("erro ao decodificar projeto: %v", err)
	}

	// Tarefa
	taskResp := doReq(t, client, http.MethodPost, "/api/v1/projects/"+proj.ID+"/tasks", auth.AccessToken, map[string]any{
		"title": "Tarefa E2E",
	})
	taskResp.Body.Close()
	if taskResp.StatusCode != http.StatusCreated {
		t.Fatalf("esperava 201 ao criar tarefa, recebi %d", taskResp.StatusCode)
	}

	// Refresh + bloqueio de reuso
	refResp := doReq(t, client, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refresh_token": auth.RefreshToken,
	})
	defer refResp.Body.Close()
	if refResp.StatusCode != http.StatusOK {
		t.Fatalf("esperava 200 no refresh, recebi %d", refResp.StatusCode)
	}

	var rotated tokenPairResponse
	if err := json.NewDecoder(refResp.Body).Decode(&rotated); err != nil {
		t.Fatalf("erro ao decodificar refresh: %v", err)
	}

	reuseResp := doReq(t, client, http.MethodPost, "/api/v1/auth/refresh", "", map[string]any{
		"refresh_token": auth.RefreshToken,
	})
	reuseResp.Body.Close()
	if reuseResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("esperava 401 no reuso de refresh token, recebi %d", reuseResp.StatusCode)
	}

	// Logout
	logoutResp := doReq(t, client, http.MethodPost, "/api/v1/auth/logout", "", map[string]any{
		"refresh_token": rotated.RefreshToken,
	})
	logoutResp.Body.Close()
	if logoutResp.StatusCode != http.StatusNoContent {
		t.Fatalf("esperava 204 no logout, recebi %d", logoutResp.StatusCode)
	}
}
