package context

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
	auth "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/auth"
	testingResolver "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/testing"
)

type resolverKey int

const (
	TestingResolverKey resolverKey = iota + 1
	AuthResolverKey
)

type limits struct {
	mu     sync.Mutex
	reset  time.Time
	counts map[string]int
}

func (l *limits) allow(key string, max int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if !now.Before(l.reset) {
		l.reset = now.Add(time.Minute)
		l.counts = make(map[string]int)
	}
	if l.counts[key] >= max || (len(l.counts) >= 8192 && l.counts[key] == 0) {
		return false
	}
	l.counts[key]++
	return true
}

func fail(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	if status == 401 {
		w.Header().Set("WWW-Authenticate", "Bearer")
	}
	if status == 429 {
		w.Header().Set("Retry-After", "60")
	}
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]any{"errors": []map[string]string{{"message": message}}})
}

// Playground uses fragments for schema discovery. Keep them out of data queries.
func operation(query string, development bool, policies Policies) (operationKey, rule, bool) {
	doc, err := parser.Parse(parser.ParseParams{Source: query})
	if err != nil {
		return operationKey{}, rule{}, false
	}
	var op *ast.OperationDefinition
	for _, def := range doc.Definitions {
		switch d := def.(type) {
		case *ast.OperationDefinition:
			if op != nil {
				return operationKey{}, rule{}, false
			}
			op = d
		case *ast.FragmentDefinition:
			if !development {
				return operationKey{}, rule{}, false
			}
		default:
			return operationKey{}, rule{}, false
		}
	}
	if op == nil || op.SelectionSet == nil || len(op.SelectionSet.Selections) != 1 {
		return operationKey{}, rule{}, false
	}
	root, ok := op.SelectionSet.Selections[0].(*ast.Field)
	if !ok {
		return operationKey{}, rule{}, false
	}
	// Use the actual field name, never the client-supplied alias or operation name.
	key := operationKey{kind: op.Operation, name: root.Name.Value}
	if key.kind == "query" && (key.name == "__schema" || key.name == "__type" || key.name == "__typename") {
		return key, rule{}, development
	}
	policy, registered := policies[key]
	return key, policy, registered && len(doc.Definitions) == 1 && validSelection(root.SelectionSet, 1)
}

// Bound nested data queries independently of the domain's field names.
func validSelection(set *ast.SelectionSet, depth int) bool {
	if set == nil {
		return true
	}
	if depth > 8 || len(set.Selections) > 64 {
		return false
	}
	for _, selection := range set.Selections {
		field, ok := selection.(*ast.Field)
		if !ok || !validSelection(field.SelectionSet, depth+1) {
			return false
		}
	}
	return true
}

func GraphQL(schema graphql.Schema, policies Policies, resolver testingResolver.TestingResolver, authResolver *auth.Resolver, development bool) http.Handler {
	var limit limits
	slots := make(chan struct{}, 4)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !limit.allow("api:"+ip, 120) {
			fail(w, 429, "Too many requests")
			return
		}
		if r.URL.RawQuery != "" {
			fail(w, 400, "URL parameters disabled")
			return
		}
		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || media != "application/json" || len(r.Header.Values("Content-Type")) != 1 {
			fail(w, 415, "Expected application/json")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		body, err := io.ReadAll(r.Body)
		if err != nil {
			var oversized *http.MaxBytesError
			if errors.As(err, &oversized) {
				fail(w, 413, "Request too large")
			} else {
				fail(w, 400, "Invalid body")
			}
			return
		}
		var req struct {
			Query         string
			OperationName string
			Variables     map[string]any
		}
		if json.Unmarshal(body, &req) != nil {
			fail(w, 400, "Invalid JSON")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		key, policy, allowed := operation(req.Query, development, policies)
		if !allowed {
			fail(w, 400, "Invalid or disallowed operation")
			return
		}
		if key.kind == "mutation" && key.name == "login" {
			if !limit.allow("login:"+ip, 5) {
				fail(w, 429, "Too many login attempts")
				return
			}
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			default:
				fail(w, 429, "Login busy")
				return
			}
		}
		if !policy.public {
			scheme, raw, ok := strings.Cut(r.Header.Get("Authorization"), " ")
			if len(r.Header.Values("Authorization")) != 1 || !ok || !strings.EqualFold(scheme, "Bearer") {
				fail(w, 401, "Access token required")
				return
			}
			ctx, err = authResolver.Authenticate(ctx, raw)
			if err != nil {
				fail(w, 401, "Invalid or expired access token")
				return
			}
			user, ok := auth.CurrentUser(ctx)
			if !ok || (policy.role != "" && user.Role != policy.role) {
				fail(w, 403, "Forbidden")
				return
			}
		}
		ctx = context.WithValue(ctx, TestingResolverKey, resolver)
		ctx = context.WithValue(ctx, AuthResolverKey, authResolver)
		result := graphql.Do(graphql.Params{Schema: schema, RequestString: req.Query, OperationName: req.OperationName, VariableValues: req.Variables, Context: ctx})
		if len(result.Errors) > 0 {
			fail(w, 400, "Operation failed. Check the input or credentials.")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
}
