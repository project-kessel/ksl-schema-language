package intermediate

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRelationBodyToSemanticErrorsOnMissingUnionBranches(t *testing.T) {
	self := &RelationBody{Kind: "self", Types: []*TypeReference{{Name: "principal"}}}

	cases := map[string]*RelationBody{
		"union left nil":      {Kind: "union", Right: self},
		"union right nil":     {Kind: "union", Left: self},
		"union both nil":      {Kind: "union"},
		"intersect left nil":  {Kind: "intersect", Right: self},
		"intersect right nil": {Kind: "intersect", Left: self},
		"except left nil":     {Kind: "except", Right: self},
		"except right nil":    {Kind: "except", Left: self},
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			expr, err := body.ToSemantic()

			assert.Error(t, err)
			assert.Nil(t, expr)
		})
	}
}

func TestDynamicRelationBodyToSemanticErrorsOnMissingUnionBranches(t *testing.T) {
	self := &DynamicRelationBody{Kind: "self", Types: []*TypeReference{{Name: "principal"}}}

	cases := map[string]*DynamicRelationBody{
		"union left nil":      {Kind: "union", Right: self},
		"union right nil":     {Kind: "union", Left: self},
		"union both nil":      {Kind: "union"},
		"intersect left nil":  {Kind: "intersect", Right: self},
		"intersect right nil": {Kind: "intersect", Left: self},
		"except left nil":     {Kind: "except", Right: self},
		"except right nil":    {Kind: "except", Left: self},
	}

	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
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

func TestNamespaceToSemanticRejectsMalformedInput(t *testing.T) {
	cases := map[string]string{
		"relation without body": `{
			"name": "ns",
			"types": [{"name": "t", "relations": [{"name": "r"}]}]
		}`,
		"null element in namespace types": `{
			"name": "ns",
			"types": [null]
		}`,
		"null element in type relations": `{
			"name": "ns",
			"types": [{"name": "t", "relations": [null]}]
		}`,
		"null type reference in body types": `{
			"name": "ns",
			"types": [{"name": "t", "relations": [{"name": "r", "body": {"kind": "self", "types": [null]}}]}]
		}`,
		"null type reference in dynamic body types": `{
			"name": "ns",
			"defined_extensions": [{
				"name": "ext",
				"types": [{
					"name": {"kind": "literal", "value": "t"},
					"visibility": "public",
					"relations": [{
						"name": {"kind": "literal", "value": "r"},
						"visibility": "public",
						"body": {"kind": "self", "types": [null]}
					}]
				}]
			}]
		}`,
		"extension type without name": `{
			"name": "ns",
			"defined_extensions": [{
				"name": "ext",
				"types": [{"visibility": "public", "relations": []}]
			}]
		}`,
		"extension relation without name": `{
			"name": "ns",
			"defined_extensions": [{
				"name": "ext",
				"types": [{
					"name": {"kind": "literal", "value": "t"},
					"visibility": "public",
					"relations": [{
						"visibility": "public",
						"body": {"kind": "self", "types": [{"name": "x"}]}
					}]
				}]
			}]
		}`,
		"dynamic reference without relation": `{
			"name": "ns",
			"defined_extensions": [{
				"name": "ext",
				"types": [{
					"name": {"kind": "literal", "value": "t"},
					"visibility": "public",
					"relations": [{
						"name": {"kind": "literal", "value": "r"},
						"visibility": "public",
						"body": {"kind": "reference"}
					}]
				}]
			}]
		}`,
		"dynamic nested reference without relation": `{
			"name": "ns",
			"defined_extensions": [{
				"name": "ext",
				"types": [{
					"name": {"kind": "literal", "value": "t"},
					"visibility": "public",
					"relations": [{
						"name": {"kind": "literal", "value": "r"},
						"visibility": "public",
						"body": {"kind": "nested_reference"}
					}]
				}]
			}]
		}`,
	}

	for name, doc := range cases {
		t.Run(name, func(t *testing.T) {
			ns, err := Load(strings.NewReader(doc))
			require.NoError(t, err)

			_, err = ns.ToSemantic()
			assert.Error(t, err)
		})
	}
}
