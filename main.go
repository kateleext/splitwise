package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"golang.org/x/oauth2"
)

const (
	clientID     = "iO5lqICUsC7ZLqiTQOe4pnkradbNZTtwyDQtHmtY"
	clientSecret = "MlaehPwPDbtQPsx0pBOsRM9w6GD7Dv07aV2QD7dU"
	authURL      = "https://secure.splitwise.com/oauth/authorize"
	tokenURL     = "https://secure.splitwise.com/oauth/token"
	apiBase      = "https://secure.splitwise.com/api/v3.0"
	redirectURL  = "http://localhost:9876/callback"
)

var oauthConf = &oauth2.Config{
	ClientID:     clientID,
	ClientSecret: clientSecret,
	Endpoint: oauth2.Endpoint{
		AuthURL:  authURL,
		TokenURL: tokenURL,
	},
	RedirectURL: redirectURL,
}

func tokenPath() string {
	home, _ := os.UserHomeDir()
	dir := filepath.Join(home, ".config", "splitwise-cli")
	os.MkdirAll(dir, 0700)
	return filepath.Join(dir, "token.json")
}

func saveToken(tok *oauth2.Token) error {
	f, err := os.Create(tokenPath())
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(tok)
}

func loadToken() (*oauth2.Token, error) {
	f, err := os.Open(tokenPath())
	if err != nil {
		return nil, err
	}
	defer f.Close()
	tok := &oauth2.Token{}
	return tok, json.NewDecoder(f).Decode(tok)
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		return exec.Command("xdg-open", url).Start()
	}
}

func authenticate() (*oauth2.Token, error) {
	state := "splitwise-cli-auth"
	authorizationURL := oauthConf.AuthCodeURL(state, oauth2.AccessTypeOffline)

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	srv := &http.Server{Addr: ":9876", Handler: mux}
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			errCh <- fmt.Errorf("invalid state parameter")
			fmt.Fprintf(w, "Authentication failed: invalid state.")
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			errCh <- fmt.Errorf("no code in callback")
			fmt.Fprintf(w, "Authentication failed: no code received.")
			return
		}
		fmt.Fprintf(w, "<html><body><h2>Authenticated! You can close this tab.</h2></body></html>")
		codeCh <- code
	})

	go func() {
		if err := srv.ListenAndServe(); err != http.ErrServerClosed {
			errCh <- err
		}
	}()

	fmt.Fprintln(os.Stderr, "Opening browser for Splitwise login...")
	fmt.Fprintf(os.Stderr, "If it doesn't open, visit:\n%s\n\n", authorizationURL)
	openBrowser(authorizationURL)

	var code string
	select {
	case code = <-codeCh:
	case err := <-errCh:
		srv.Shutdown(context.Background())
		return nil, err
	}

	srv.Shutdown(context.Background())

	tok, err := oauthConf.Exchange(context.Background(), code)
	if err != nil {
		return nil, fmt.Errorf("token exchange failed: %w", err)
	}

	if err := saveToken(tok); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not save token: %v\n", err)
	}

	return tok, nil
}

func getToken() (*oauth2.Token, error) {
	tok, err := loadToken()
	if err == nil {
		return tok, nil
	}
	return authenticate()
}

// apiGet makes an authenticated GET request and prints the JSON response.
func apiGet(tok *oauth2.Token, endpoint string, params url.Values) error {
	client := oauthConf.Client(context.Background(), tok)
	u := apiBase + endpoint
	if len(params) > 0 {
		u += "?" + params.Encode()
	}

	resp, err := client.Get(u)
	if err != nil {
		return fmt.Errorf("API request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API returned status %d", resp.StatusCode)
	}

	var result json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	out, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(out))
	return nil
}

// parseFlags parses --key value pairs from args into a map.
func parseFlags(args []string) map[string]string {
	flags := make(map[string]string)
	for i := 0; i < len(args); i++ {
		if strings.HasPrefix(args[i], "--") && i+1 < len(args) {
			flags[args[i][2:]] = args[i+1]
			i++
		}
	}
	return flags
}

func printHelp() {
	fmt.Print(`splitwise-cli — Query your Splitwise data from the terminal

Usage:
  splitwise-cli <command> [flags]

Commands:
  expenses      List your expenses (JSON)
  friends       List your friends with balances (JSON)
  groups        List your groups (JSON)
  currencies    List supported currencies (JSON)
  categories    List expense categories (JSON)
  me            Show your current user profile (JSON)
  login         Force re-authentication
  logout        Remove saved credentials

Expense Flags:
  --limit N           Number of expenses (default: 20)
  --offset N          Skip first N expenses (for pagination)
  --group-id ID       Filter by group ID (0 = non-group expenses)
  --friend-id ID      Filter by friend ID
  --dated-after DATE  Only expenses after this date (ISO 8601, e.g. 2024-01-01)
  --dated-before DATE Only expenses before this date
  --updated-after DATE Only expenses updated after this date

General Flags:
  --help              Show this help message

Examples:
  splitwise-cli expenses
  splitwise-cli expenses --limit 50 --dated-after 2024-06-01
  splitwise-cli expenses --group-id 12345
  splitwise-cli friends
  splitwise-cli groups
  splitwise-cli me
  splitwise-cli expenses | jq '.expenses[].description'

Authentication:
  On first use, a browser window opens for Splitwise OAuth login.
  Token is saved to ~/.config/splitwise-cli/token.json
  Use "login" to re-authenticate or "logout" to clear credentials.

Installation:
  macOS (Homebrew):  brew install kate/tap/splitwise-cli
  macOS (manual):    make install  (copies to /usr/local/bin)
  Windows:           Download .exe from Releases, add to PATH
  go install:        go install github.com/kate/splitwise-cli@latest
`)
}

func main() {
	args := os.Args[1:]

	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || args[0] == "help" {
		printHelp()
		os.Exit(0)
	}

	cmd := args[0]
	flags := parseFlags(args[1:])

	switch cmd {
	case "login":
		tok, err := authenticate()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		_ = tok
		fmt.Fprintln(os.Stderr, "Authenticated successfully.")

	case "logout":
		if err := os.Remove(tokenPath()); err != nil && !os.IsNotExist(err) {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintln(os.Stderr, "Logged out. Token removed.")

	case "expenses":
		tok, err := getToken()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		params := url.Values{}
		if v, ok := flags["limit"]; ok {
			params.Set("limit", v)
		} else {
			params.Set("limit", "20")
		}
		if v, ok := flags["offset"]; ok {
			params.Set("offset", v)
		}
		if v, ok := flags["group-id"]; ok {
			params.Set("group_id", v)
		}
		if v, ok := flags["friend-id"]; ok {
			params.Set("friend_id", v)
		}
		if v, ok := flags["dated-after"]; ok {
			params.Set("dated_after", v)
		}
		if v, ok := flags["dated-before"]; ok {
			params.Set("dated_before", v)
		}
		if v, ok := flags["updated-after"]; ok {
			params.Set("updated_after", v)
		}
		if err := apiGet(tok, "/get_expenses", params); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

	case "friends":
		tok, err := getToken()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if err := apiGet(tok, "/get_friends", nil); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

	case "groups":
		tok, err := getToken()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if err := apiGet(tok, "/get_groups", nil); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

	case "currencies":
		tok, err := getToken()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if err := apiGet(tok, "/get_currencies", nil); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

	case "categories":
		tok, err := getToken()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if err := apiGet(tok, "/get_categories", nil); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

	case "me":
		tok, err := getToken()
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		if err := apiGet(tok, "/get_current_user", nil); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", cmd)
		printHelp()
		os.Exit(1)
	}
}
