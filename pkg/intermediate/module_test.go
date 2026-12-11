package intermediate

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRelationBodyToSemanticErrorsOnMissingUnionBranches(t *testing.T) {
	for _, kind := range []string{"union", "intersect", "except"} {
		t.Run(kind, func(t *testing.T) {
			body := &RelationBody{Kind: kind}

			expr, err := body.ToSemantic()

			assert.Error(t, err)
			assert.Nil(t, expr)
		})
	}
}

func TestDynamicRelationBodyToSemanticErrorsOnMissingUnionBranches(t *testing.T) {
	for _, kind := range []string{"union", "intersect", "except"} {
		t.Run(kind, func(t *testing.T) {
			body := &DynamicRelationBody{Kind: kind}

			expr, err := body.ToSemantic()

			assert.Error(t, err)
			assert.Nil(t, expr)
		})
	}
}

func TestRelationBodyToSemanticUnionOfSelfReferences(t *testing.T) {
	self := func() *RelationBody {
		return &RelationBody{
			Kind:  "self",
			Types: []*TypeReference{{Name: "principal"}},
		}
	}

	body := &RelationBody{Kind: "union", Left: self(), Right: self()}

	expr, err := body.ToSemantic()

	require.NoError(t, err)
	assert.NotNil(t, expr)
}
