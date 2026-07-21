// Package pkgsite is a small typed client for the pkg.go.dev v1beta API.
//
// The API is documented by an OpenAPI specification at
// https://pkg.go.dev/v1beta/openapi.yaml. All endpoints are read-only.
package pkgsite

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

// DefaultBaseURL is the production endpoint of the pkgsite API.
const DefaultBaseURL = "https://pkg.go.dev/v1beta"

// Client talks to the pkgsite API.
type Client struct {
	base string
	http *http.Client
}

// New returns a Client. The base URL can be overridden with the
// GOSHELF_API_BASE environment variable (useful for tests and mirrors).
func New() *Client {
	base := os.Getenv("GOSHELF_API_BASE")
	if base == "" {
		base = DefaultBaseURL
	}
	return &Client{
		base: strings.TrimRight(base, "/"),
		http: &http.Client{Timeout: 20 * time.Second},
	}
}

type apiError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (c *Client) get(ctx context.Context, p string, q url.Values, out any) error {
	u := c.base + p
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "goshelf/1.0 (terminal explorer for pkg.go.dev)")
	req.Header.Set("Accept", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	closeErr := res.Body.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if res.StatusCode != http.StatusOK {
		var ae apiError
		if json.Unmarshal(body, &ae) == nil && ae.Message != "" {
			return fmt.Errorf("%s (HTTP %d)", ae.Message, res.StatusCode)
		}
		return fmt.Errorf("HTTP %d from %s", res.StatusCode, p)
	}
	return json.Unmarshal(body, out)
}

type page[T any] struct {
	Items         []T    `json:"items"`
	Total         int    `json:"total"`
	NextPageToken string `json:"nextPageToken"`
}

// SearchResult is one hit from the /search endpoint.
type SearchResult struct {
	PackagePath string `json:"packagePath"`
	ModulePath  string `json:"modulePath"`
	Version     string `json:"version"`
	Synopsis    string `json:"synopsis"`
}

// SearchPage is a page of search results.
type SearchPage struct {
	Items []SearchResult
	Total int
}

// Search queries the package index.
func (c *Client) Search(ctx context.Context, query string, limit int) (SearchPage, error) {
	var p page[SearchResult]
	q := url.Values{"q": {query}, "limit": {strconv.Itoa(limit)}}
	if err := c.get(ctx, "/search", q, &p); err != nil {
		return SearchPage{}, err
	}
	return SearchPage{Items: p.Items, Total: p.Total}, nil
}

// License describes one license file of a module.
type License struct {
	Types    []string `json:"types"`
	FilePath string   `json:"filePath"`
}

// Package is the /package/{path} response.
type Package struct {
	Path              string    `json:"path"`
	Name              string    `json:"name"`
	Synopsis          string    `json:"synopsis"`
	ModulePath        string    `json:"modulePath"`
	Version           string    `json:"version"`
	GOOS              string    `json:"goos"`
	GOARCH            string    `json:"goarch"`
	IsLatest          bool      `json:"isLatest"`
	IsStandardLibrary bool      `json:"isStandardLibrary"`
	IsRedistributable bool      `json:"isRedistributable"`
	Imports           []string  `json:"imports"`
	Licenses          []License `json:"licenses"`
	Docs              string    `json:"docs"`
}

// GetPackage fetches package metadata, including its import list and licenses.
func (c *Client) GetPackage(ctx context.Context, pkgPath string) (Package, error) {
	var p Package
	q := url.Values{"imports": {"true"}, "licenses": {"true"}}
	err := c.get(ctx, "/package/"+pkgPath, q, &p)
	return p, err
}

// Module is the /module/{path} response.
type Module struct {
	Path              string `json:"path"`
	Version           string `json:"version"`
	RepoURL           string `json:"repoUrl"`
	IsLatest          bool   `json:"isLatest"`
	IsStandardLibrary bool   `json:"isStandardLibrary"`
	IsRedistributable bool   `json:"isRedistributable"`
	HasGoMod          bool   `json:"hasGoMod"`
}

// GetModule fetches module metadata (used for the repository URL).
func (c *Client) GetModule(ctx context.Context, modulePath string) (Module, error) {
	var m Module
	err := c.get(ctx, "/module/"+modulePath, nil, &m)
	return m, err
}

// ModuleVersion is one entry from the /versions/{path} endpoint.
type ModuleVersion struct {
	ModulePath        string    `json:"modulePath"`
	Version           string    `json:"version"`
	CommitTime        time.Time `json:"commitTime"`
	LatestVersion     string    `json:"latestVersion"`
	Deprecated        bool      `json:"deprecated"`
	DeprecationReason string    `json:"deprecationReason"`
	Retracted         bool      `json:"retracted"`
	RetractionReason  string    `json:"retractionReason"`
	HasGoMod          bool      `json:"hasGoMod"`
}

// Versions lists the tagged versions of a module, newest first.
func (c *Client) Versions(ctx context.Context, modulePath string, limit int) ([]ModuleVersion, int, error) {
	var p page[ModuleVersion]
	q := url.Values{"limit": {strconv.Itoa(limit)}}
	if err := c.get(ctx, "/versions/"+modulePath, q, &p); err != nil {
		return nil, 0, err
	}
	return p.Items, p.Total, nil
}

// Symbol is one exported symbol of a package.
type Symbol struct {
	Name     string `json:"name"`
	Kind     string `json:"kind"`
	Parent   string `json:"parent"`
	Synopsis string `json:"synopsis"`
}

type packageSymbols struct {
	ModulePath string       `json:"modulePath"`
	Version    string       `json:"version"`
	Symbols    page[Symbol] `json:"symbols"`
}

// Symbols lists the exported symbols of a package.
func (c *Client) Symbols(ctx context.Context, pkgPath string, limit int) ([]Symbol, int, error) {
	var ps packageSymbols
	q := url.Values{"limit": {strconv.Itoa(limit)}}
	if err := c.get(ctx, "/symbols/"+pkgPath, q, &ps); err != nil {
		return nil, 0, err
	}
	return ps.Symbols.Items, ps.Symbols.Total, nil
}

type packageImportedBy struct {
	ModulePath string       `json:"modulePath"`
	Version    string       `json:"version"`
	ImportedBy page[string] `json:"importedBy"`
}

// ImportedBy lists packages that import pkgPath (outside its own module).
func (c *Client) ImportedBy(ctx context.Context, pkgPath string, limit int) ([]string, int, error) {
	var ib packageImportedBy
	q := url.Values{"limit": {strconv.Itoa(limit)}}
	if err := c.get(ctx, "/imported-by/"+pkgPath, q, &ib); err != nil {
		return nil, 0, err
	}
	return ib.ImportedBy.Items, ib.ImportedBy.Total, nil
}

// Vulnerability is one entry from the Go vulnerability database.
type Vulnerability struct {
	ID           string `json:"id"`
	Summary      string `json:"summary"`
	Details      string `json:"details"`
	FixedVersion string `json:"fixedVersion"`
}

// Vulns lists known vulnerabilities for the module or package at path.
func (c *Client) Vulns(ctx context.Context, path string, limit int) ([]Vulnerability, int, error) {
	var p page[Vulnerability]
	q := url.Values{"limit": {strconv.Itoa(limit)}}
	if err := c.get(ctx, "/vulns/"+path, q, &p); err != nil {
		return nil, 0, err
	}
	return p.Items, p.Total, nil
}
