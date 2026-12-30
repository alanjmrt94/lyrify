package spotify

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/alanjmrt94/lyrify/internal/fsutil"
)

const (
	spotifyAuthorizeURL = "https://accounts.spotify.com/authorize"
	spotifyTokenURL     = "https://accounts.spotify.com/api/token"
	spotifyLoginPort    = "43821"
	spotifyRedirectURI  = "http://127.0.0.1:" + spotifyLoginPort + "/callback"
	spotifyScopes       = "user-read-currently-playing user-read-playback-state user-modify-playback-state"
)

func webAPIAuthPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lyrify", webAPITokenFileName), nil
}

func loadWebAPIAuth() (webAPIAuthFile, error) {
	path, err := webAPIAuthPath()
	if err != nil {
		return webAPIAuthFile{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return webAPIAuthFile{}, err
	}
	var auth webAPIAuthFile
	if err := json.Unmarshal(data, &auth); err != nil {
		return webAPIAuthFile{}, err
	}
	return auth, nil
}

func saveWebAPIAuth(auth webAPIAuthFile) error {
	path, err := webAPIAuthPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(auth, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(path, data, 0o600)
}

func (c *webAPIClient) ensureToken(ctx context.Context) error {
	if strings.TrimSpace(c.token) != "" {
		return nil
	}
	return c.refreshToken(ctx)
}

func (c *webAPIClient) refreshToken(ctx context.Context) error {
	if c.refresh == "" || c.clientID == "" {
		return fmt.Errorf("webapi: no hay refresh token / client id")
	}
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", c.refresh)
	form.Set("client_id", c.clientID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, spotifyTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webapi refresh: HTTP %d", resp.StatusCode)
	}
	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tok); err != nil {
		return err
	}
	if tok.AccessToken == "" {
		return fmt.Errorf("webapi refresh: token vacío")
	}
	c.token = tok.AccessToken
	if tok.RefreshToken != "" {
		c.refresh = tok.RefreshToken
	}
	_ = saveWebAPIAuth(webAPIAuthFile{
		AccessToken:  c.token,
		RefreshToken: c.refresh,
		ClientID:     c.clientID,
		Expiry:       time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second),
	})
	return nil
}

// LoginWebAPI runs Spotify OAuth PKCE on localhost and stores the tokens.
func LoginWebAPI(ctx context.Context) error {
	clientID := strings.TrimSpace(os.Getenv(webAPIClientIDEnv))
	if clientID == "" {
		if auth, err := loadWebAPIAuth(); err == nil {
			clientID = strings.TrimSpace(auth.ClientID)
		}
	}
	if clientID == "" {
		return fmt.Errorf("webapi: definí %s (app de Spotify Developer Dashboard)", webAPIClientIDEnv)
	}

	verifier, err := randomURLToken(64)
	if err != nil {
		return err
	}
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	state, err := randomURLToken(16)
	if err != nil {
		return err
	}

	ln, err := net.Listen("tcp", "127.0.0.1:"+spotifyLoginPort)
	if err != nil {
		return fmt.Errorf("webapi: no se pudo abrir %s: %w", spotifyRedirectURI, err)
	}
	defer ln.Close()

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("state") != state {
			http.Error(w, "state inválido", http.StatusBadRequest)
			errCh <- fmt.Errorf("webapi: state OAuth inválido")
			return
		}
		if errMsg := r.URL.Query().Get("error"); errMsg != "" {
			http.Error(w, errMsg, http.StatusBadRequest)
			errCh <- fmt.Errorf("webapi: %s", errMsg)
			return
		}
		code := r.URL.Query().Get("code")
		if code == "" {
			http.Error(w, "sin code", http.StatusBadRequest)
			errCh <- fmt.Errorf("webapi: callback sin code")
			return
		}
		_, _ = io.WriteString(w, "Lyrify: ya podés cerrar esta pestaña.")
		codeCh <- code
	})
	srv := &http.Server{Handler: mux}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	authURL, _ := url.Parse(spotifyAuthorizeURL)
	q := authURL.Query()
	q.Set("client_id", clientID)
	q.Set("response_type", "code")
	q.Set("redirect_uri", spotifyRedirectURI)
	q.Set("code_challenge_method", "S256")
	q.Set("code_challenge", challenge)
	q.Set("state", state)
	q.Set("scope", spotifyScopes)
	authURL.RawQuery = q.Encode()

	fmt.Fprintf(os.Stderr, "lyrify: abrí esta URL si el navegador no arranca:\n%s\n", authURL.String())
	openBrowser(authURL.String())

	var code string
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		return err
	case code = <-codeCh:
	case <-time.After(3 * time.Minute):
		return fmt.Errorf("webapi: se agotó el tiempo de login")
	}

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", spotifyRedirectURI)
	form.Set("client_id", clientID)
	form.Set("code_verifier", verifier)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, spotifyTokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	httpClient := &http.Client{Timeout: webAPIHTTPTimeout}
	resp, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webapi token: HTTP %d", resp.StatusCode)
	}
	var tok struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tok); err != nil {
		return err
	}
	if tok.AccessToken == "" {
		return fmt.Errorf("webapi: token vacío")
	}
	return saveWebAPIAuth(webAPIAuthFile{
		AccessToken:  tok.AccessToken,
		RefreshToken: tok.RefreshToken,
		ClientID:     clientID,
		Expiry:       time.Now().Add(time.Duration(tok.ExpiresIn) * time.Second),
	})
}

func randomURLToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func openBrowser(u string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		cmd = exec.Command("open", u)
	default:
		cmd = exec.Command("xdg-open", u)
	}
	_ = cmd.Start()
}
