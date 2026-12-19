package context

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
	testingResolver "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/testing"
)

type resolverKey int

const TestingResolverKey resolverKey = 1

type Guard struct {
	digest   [32]byte
	mu       sync.Mutex
	reset    time.Time
	requests int
}

func NewGuard(token string) (*Guard, error) {
	raw, err := hex.DecodeString(token)
	if err != nil || len(raw) != 32 || strings.Trim(token, token[:1]) == "" {
		return nil, errors.New("set API_TOKEN to a random 32-byte secret encoded as 64 hex characters")
	}
	return &Guard{digest: sha256.Sum256([]byte(token))}, nil
}

// One request budget for the single shared credential, independent of proxy headers.
func (g *Guard) allow() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	if !now.Before(g.reset) {
		g.reset = now.Add(time.Minute)
		g.requests = 0
	}
	g.requests++
	return g.requests <= 120
}

func (g *Guard) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", "POST")
			http.Error(w, "method not allowed", 405)
			return
		}
		headers := r.Header.Values("Authorization")
		scheme, token, ok := strings.Cut(r.Header.Get("Authorization"), " ")
		got := sha256.Sum256([]byte(token))
		if len(headers) != 1 || !ok || !strings.EqualFold(scheme, "Bearer") || subtle.ConstantTimeCompare(got[:], g.digest[:]) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", 401)
			return
		}
		if !g.allow() {
			w.Header().Set("Retry-After", "60")
			http.Error(w, "too many requests", 429)
			return
		}
		if r.URL.RawQuery != "" {
			http.Error(w, "URL parameters are disabled", 400)
			return
		}
		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || media != "application/json" || len(r.Header.Values("Content-Type")) != 1 {
			http.Error(w, "application/json required", 415)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// Playground uses fragments for schema discovery. Keep them out of data queries.
func allowedQuery(query string, development bool) bool {
	doc, err := parser.Parse(parser.ParseParams{Source: query})
	if err != nil {
		return false
	}
	var op *ast.OperationDefinition
	for _, def := range doc.Definitions {
		switch d := def.(type) {
		case *ast.OperationDefinition:
			if op != nil {
				return false
			}
			op = d
		case *ast.FragmentDefinition:
			if !development {
				return false
			}
		default:
			return false
		}
	}
	if op == nil || op.Operation != "query" || op.SelectionSet == nil || len(op.SelectionSet.Selections) != 1 {
		return false
	}
	root, ok := op.SelectionSet.Selections[0].(*ast.Field)
	if !ok {
		return false
	}
	if development && (root.Name.Value == "__schema" || root.Name.Value == "__type" || root.Name.Value == "__typename") {
		return true
	}
	if len(doc.Definitions) != 1 || root.Name.Value != "view_testing" || root.SelectionSet == nil || len(root.SelectionSet.Selections) > 4 {
		return false
	}
	for _, selection := range root.SelectionSet.Selections {
		field, ok := selection.(*ast.Field)
		if !ok || field.SelectionSet != nil {
			return false
		}
		switch field.Name.Value {
		case "id", "name", "testing_type_id", "testing_type_name":
		default:
			return false
		}
	}
	return true
}

func GraphQL(schema graphql.Schema, resolver testingResolver.TestingResolver, development bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			var limit *http.MaxBytesError
			if errors.As(err, &limit) {
				http.Error(w, "request too large", 413)
			} else {
				http.Error(w, "invalid body", 400)
			}
			return
		}
		var req struct {
			Query         string
			OperationName string
			Variables     map[string]interface{}
		}
		if json.Unmarshal(body, &req) != nil || !allowedQuery(req.Query, development) {
			http.Error(w, "invalid or disallowed GraphQL query", 400)
			return
		}
		ctx := context.WithValue(r.Context(), TestingResolverKey, resolver)
		result := graphql.Do(graphql.Params{Schema: schema, RequestString: req.Query, OperationName: req.OperationName, VariableValues: req.Variables, Context: ctx})
		w.Header().Set("Content-Type", "application/json")
		if len(result.Errors) > 0 {
			w.WriteHeader(400)
			io.WriteString(w, `{"errors":[{"message":"Query failed"}]}`)
			return
		}
		json.NewEncoder(w).Encode(result)
	})
}
