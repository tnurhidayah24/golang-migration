package context

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/graphql/language/ast"
	"github.com/graphql-go/graphql/language/parser"
	"github.com/tnurhidayah24/golang-migration/app/config"
	"github.com/tnurhidayah24/golang-migration/app/exception"
	auth "github.com/tnurhidayah24/golang-migration/app/graphql/resolver/auth"
	authService "github.com/tnurhidayah24/golang-migration/app/service/auth"
)

type resolverKey int

const AuthResolverKey resolverKey = 1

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

func GraphQL(schema graphql.Schema, policies Policies, prepareCtx func(context.Context) context.Context, authResolver *auth.Resolver, sessions *authService.Service, cfg config.API) http.Handler {
	return NewGuard(sessions, cfg).GraphQL(schema, policies, prepareCtx, authResolver)
}

func (g *Guard) GraphQL(schema graphql.Schema, policies Policies, prepareCtx func(context.Context) context.Context, authResolver *auth.Resolver) http.Handler {
	cfg := g.cfg
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := g.Begin(w, r, false, true)
		if err != nil {
			exception.Write(w, err)
			return
		}
		var req struct {
			Query         string
			OperationName string
			Variables     map[string]any
		}
		if json.Unmarshal(body, &req) != nil {
			exception.Write(w, exception.ErrJSON)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), cfg.QueryTimeout)
		defer cancel()
		key, policy, allowed := operation(req.Query, cfg.Development, policies)
		if !allowed {
			exception.Write(w, exception.ErrValidation)
			return
		}
		if key.kind == "mutation" && key.name == "login" {
			release, err := g.LoginSlot(r)
			if err != nil {
				exception.Write(w, err)
				return
			}
			defer release()
		}
		if !policy.public {
			ctx, err = g.Authorize(ctx, r, policy.role)
			if err != nil {
				exception.Write(w, err)
				return
			}
		}
		ctx = context.WithValue(ctx, AuthResolverKey, authResolver)
		if prepareCtx != nil {
			ctx = prepareCtx(ctx)
		}
		result := graphql.Do(graphql.Params{Schema: schema, RequestString: req.Query, OperationName: req.OperationName, VariableValues: req.Variables, Context: ctx})
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			exception.Write(w, ctx.Err())
			return
		}
		if len(result.Errors) > 0 {
			exception.Write(w, exception.FromGraphQL(result.Errors[0]))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
}
