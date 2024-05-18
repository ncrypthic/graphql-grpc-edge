package generator_test

import (
	"testing"

	generator "github.com/ncrypthic/graphql-grpc-edge/generator"
)

func TestTypeInfo(t *testing.T) {
	types := []generator.TypeInfo{
		{
			Name:     "String",
			Prefix:   "graphql",
			IsScalar: true,
		},
		{
			Name:       "String",
			Prefix:     "graphql",
			IsScalar:   true,
			IsRepeated: true,
		},
		{
			Name:      "String",
			Prefix:    "graphql",
			IsScalar:  true,
			IsNonNull: true,
		},
		{
			Name:       "String",
			Prefix:     "graphql",
			IsScalar:   true,
			IsRepeated: true,
			IsNonNull:  true,
		},
		{
			Name:   "Empty",
			Suffix: "Input",
		},
		{
			Name:       "Empty",
			Suffix:     "Input",
			IsRepeated: true,
		},
		{
			Name:      "Empty",
			Suffix:    "Input",
			IsNonNull: true,
		},
		{
			Name:       "Empty",
			Suffix:     "Input",
			IsRepeated: true,
			IsNonNull:  true,
		},
	}
	results := []string{
		"graphql.String",
		"graphql.NewList(graphql.String)",
		"graphql.NewNonNull(graphql.String)",
		"graphql.NewList(graphql.NewNonNull(graphql.String))",
		"GraphQL_EmptyInput",
		"graphql.NewList(GraphQL_EmptyInput)",
		"graphql.NewNonNull(GraphQL_EmptyInput)",
		"graphql.NewList(graphql.NewNonNull(GraphQL_EmptyInput))",
	}
	for idx, typ := range types {
		if results[idx] != typ.GetName() {
			t.Fatalf("TypeInfo.GetName %s != %s", results[idx], typ.GetName())
		}
	}
}
