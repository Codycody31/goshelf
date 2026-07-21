// Command mockapi serves a tiny offline imitation of the pkg.go.dev v1beta
// API. It exists for development and demos without network access:
//
//	go run ./hack/mockapi &
//	GOSHELF_API_BASE=http://localhost:7070 go run .
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type obj = map[string]any

func page(items any, total int) obj {
	return obj{"items": items, "total": total, "nextPageToken": ""}
}

var searchResults = []obj{
	{"packagePath": "gopkg.in/yaml.v3", "modulePath": "gopkg.in/yaml.v3", "version": "v3.0.1",
		"synopsis": "Package yaml implements YAML support for the Go language."},
	{"packagePath": "github.com/charmbracelet/bubbletea", "modulePath": "github.com/charmbracelet/bubbletea", "version": "v1.3.10",
		"synopsis": "Package tea provides a framework for building rich terminal user interfaces."},
	{"packagePath": "github.com/google/go-cmp/cmp", "modulePath": "github.com/google/go-cmp", "version": "v0.7.0",
		"synopsis": "Package cmp determines equality of values."},
	{"packagePath": "sigs.k8s.io/yaml", "modulePath": "sigs.k8s.io/yaml", "version": "v1.6.0",
		"synopsis": "Package yaml provides YAML marshaling built on top of encoding/json."},
	{"packagePath": "net/http", "modulePath": "std", "version": "go1.24.0",
		"synopsis": "Package http provides HTTP client and server implementations."},
}

func main() {
	addr := ":7070"
	if len(os.Args) > 1 {
		addr = os.Args[1]
	}
	mux := http.NewServeMux()

	send := func(w http.ResponseWriter, v any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(v)
	}

	mux.HandleFunc("/search", func(w http.ResponseWriter, r *http.Request) {
		q := strings.ToLower(r.URL.Query().Get("q"))
		var hits []obj
		for _, s := range searchResults {
			if q == "" || strings.Contains(strings.ToLower(s["packagePath"].(string)), q) ||
				strings.Contains(strings.ToLower(s["synopsis"].(string)), q) {
				hits = append(hits, s)
			}
		}
		send(w, page(hits, 1000))
	})

	mux.HandleFunc("/package/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/package/")
		send(w, obj{
			"path": p, "name": p[strings.LastIndex(p, "/")+1:],
			"modulePath": modOf(p), "version": "v1.2.3",
			"synopsis": "Synthetic package served by mockapi for offline development.",
			"isLatest": true, "isStandardLibrary": !strings.Contains(p, "."),
			"isRedistributable": true, "goos": "all", "goarch": "all",
			"imports":  []string{"fmt", "os", "strings", "github.com/example/dep"},
			"licenses": []obj{{"types": []string{"MIT"}, "filePath": "LICENSE"}},
		})
	})

	mux.HandleFunc("/module/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/module/")
		send(w, obj{"path": p, "version": "v1.2.3", "repoUrl": "https://" + p,
			"isLatest": true, "hasGoMod": true, "isRedistributable": true})
	})

	mux.HandleFunc("/versions/", func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		vs := []obj{}
		for i := 0; i < 8; i++ {
			vs = append(vs, obj{
				"version": fmt.Sprintf("v1.%d.0", 8-i), "latestVersion": "v1.8.0",
				"commitTime": now.AddDate(0, -i*2, 0).Format(time.RFC3339),
				"retracted":  i == 3, "retractionReason": map[bool]string{true: "build breakage", false: ""}[i == 3],
			})
		}
		send(w, page(vs, 8))
	})

	mux.HandleFunc("/symbols/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/symbols/")
		syms := []obj{
			{"name": "Version", "kind": "Constant", "synopsis": "const Version = \"1.2.3\""},
			{"name": "ErrClosed", "kind": "Variable", "synopsis": "var ErrClosed = errors.New(\"closed\")"},
			{"name": "New", "kind": "Function", "synopsis": "func New(opts ...Option) *Client"},
			{"name": "Marshal", "kind": "Function", "synopsis": "func Marshal(v any) ([]byte, error)"},
			{"name": "Client", "kind": "Type", "synopsis": "type Client struct{ ... }"},
			{"name": "Do", "kind": "Method", "parent": "Client", "synopsis": "func (c *Client) Do(req *Request) (*Response, error)"},
			{"name": "Close", "kind": "Method", "parent": "Client", "synopsis": "func (c *Client) Close() error"},
		}
		send(w, obj{"modulePath": modOf(p), "version": "v1.2.3", "symbols": page(syms, len(syms))})
	})

	mux.HandleFunc("/imported-by/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/imported-by/")
		send(w, obj{"modulePath": modOf(p), "version": "latest",
			"importedBy": page([]string{
				"github.com/example/app/server",
				"github.com/example/cli/cmd",
				"gitlab.com/acme/pipeline",
			}, 5704)})
	})

	mux.HandleFunc("/vulns/", func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/vulns/")
		if strings.Contains(p, "yaml") {
			send(w, page([]obj{
				{"id": "GO-2022-0956", "summary": "Excessive resource consumption in YAML parsing",
					"fixedVersion": "v3.0.1"},
			}, 1))
			return
		}
		send(w, page([]obj{}, 0))
	})

	log.Printf("mockapi listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func modOf(p string) string {
	if !strings.Contains(p, ".") {
		return "std"
	}
	parts := strings.SplitN(p, "/", 4)
	if len(parts) >= 3 {
		return strings.Join(parts[:3], "/")
	}
	return p
}
