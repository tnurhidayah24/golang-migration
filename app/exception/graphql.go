package exception

import "github.com/graphql-go/graphql/gqlerrors"

func FromGraphQL(item gqlerrors.FormattedError) error {
	if len(item.Path) == 0 {
		return ErrValidation
	}
	if located, ok := item.OriginalError().(*gqlerrors.Error); ok && located.OriginalError != nil {
		return located.OriginalError
	}
	return ErrInternal
}
