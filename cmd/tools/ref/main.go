package main

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}

// this executable will not be run on prod
func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: ref <spotify authorization code>")
		os.Exit(1)
	}
	os.Exit(run(os.Args[1]))
}

func run(authCode string) int {
	godotenv.Load()

	clientID := os.Getenv("SPOTIFY_CLIENT_ID")
	clientSecret := os.Getenv("SPOTIFY_CLIENT_SECRET")
	redirectURI := os.Getenv("SPOTIFY_REDIRECT_URI")

	if clientID == "" || clientSecret == "" {
		fmt.Fprintln(os.Stderr, "SPOTIFY_CLIENT_ID or SPOTIFY_CLIENT_SECRET not set")
		return 1
	}
	if authCode == "" {
		fmt.Fprintln(os.Stderr, "Spotify authorization code is required")
		return 1
	}

	data := url.Values{}
	data.Set("grant_type", "authorization_code")
	data.Set("code", authCode)
	data.Set("redirect_uri", redirectURI)

	req, err := http.NewRequest(
		http.MethodPost,
		"https://accounts.spotify.com/api/token",
		io.NopCloser(strings.NewReader(data.Encode())),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create Spotify token request: %v\n", err)
		return 1
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	credentials := base64.StdEncoding.EncodeToString(
		[]byte(clientID + ":" + clientSecret),
	)
	req.Header.Set("Authorization", "Basic "+credentials)

	client := &http.Client{}

	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to request Spotify token: %v\n", err)
		return 1
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read Spotify token response: %v\n", err)
		return 1
	}

	if resp.StatusCode != http.StatusOK {
		fmt.Fprintf(os.Stderr, "Spotify token exchange failed: %s\n%s\n", resp.Status, string(body))
		return 1
	}

	var token TokenResponse
	if err := json.Unmarshal(body, &token); err != nil {
		fmt.Fprintf(os.Stderr, "failed to decode Spotify token response: %v\n", err)
		return 1
	}

	fmt.Println("Access Token:")
	fmt.Println(token.AccessToken)

	fmt.Println()

	fmt.Println("Refresh Token:")
	fmt.Println(token.RefreshToken)
	return 0
}
