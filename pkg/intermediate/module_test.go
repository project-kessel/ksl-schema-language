package intermediate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetRelationBodyErrorsOnMissingBranches(t *testing.T) {
	self := &RelationBody{Kind: "self", Types: []*TypeReference{{Name: "principal"}}}
	dynSelf := &DynamicRelationBody{Kind: "self", Types: []*TypeReference{{Name: "principal"}}}

	for _, kind := range []string{"union", "intersect", "except"} {
		for name, body := range map[string]*RelationBody{
			"left nil":  {Kind: kind, Right: self},
			"right nil": {Kind: kind, Left: self},
			"both nil":  {Kind: kind},
		} {
			t.Run("RelationBody/"+kind+"/"+name, func(t *testing.T) {
				expr, err := body.ToSemantic()
				assert.Error(t, err)
				assert.Nil(t, expr)
			})
		}

		for name, body := range map[string]*DynamicRelationBody{
			"left nil":  {Kind: kind, Right: dynSelf},
			"right nil": {Kind: kind, Left: dynSelf},
			"both nil":  {Kind: kind},
		} {
			t.Run("DynamicRelationBody/"+kind+"/"+name, func(t *testing.T) {
				expr, err := body.ToSemantic()
				assert.Error(t, err)
				assert.Nil(t, expr)
			})
		}
	}
}

func TestRelationBodyToSemanticUnionOfSelfReferences(t *testing.T) {
	self := &RelationBody{Kind: "self", Types: []*TypeReference{{Name: "principal"}}}
	body := &RelationBody{Kind: "union", Left: self, Right: self}

	expr, err := body.ToSemantic()
	require.NoError(t, err)
	assert.NotNil(t, expr)
}

func TestNamespaceToSemanticRejectsMalformedInput(t *testing.T) {
	extBody := func(body string) string {
		return fmt.Sprintf(
			`{"name":"ns","defined_extensions":[{"name":"ext","types":[{"name":{"kind":"literal","value":"t"},"visibility":"public","relations":[{"name":{"kind":"literal","value":"r"},"visibility":"public","body":%s}]}]}]}`,
			body,
		)
	}

	cases := map[string]string{
		"relation without body":                     `{"name":"ns","types":[{"name":"t","relations":[{"name":"r"}]}]}`,
		"null namespace type":                       `{"name":"ns","types":[null]}`,
		"null namespace extension reference":        `{"name":"ns","extension_references":[null]}`,
		"null namespace extension definition":       `{"name":"ns","defined_extensions":[null]}`,
		"null type extension reference":             `{"name":"ns","types":[{"name":"t","extensions":[null]}]}`,
		"null type relation":                        `{"name":"ns","types":[{"name":"t","relations":[null]}]}`,
		"null relation extension reference":         `{"name":"ns","types":[{"name":"t","relations":[{"name":"r","body":{"kind":"self","types":[]},"extensions":[null]}]}]}`,
		"null type reference in body":               `{"name":"ns","types":[{"name":"t","relations":[{"name":"r","body":{"kind":"self","types":[null]}}]}]}`,
		"null extension type":                       `{"name":"ns","defined_extensions":[{"name":"ext","types":[null]}]}`,
		"null dynamic type relation":                `{"name":"ns","defined_extensions":[{"name":"ext","types":[{"name":{"kind":"literal","value":"t"},"visibility":"public","relations":[null]}]}]}`,
		"extension type without name":               `{"name":"ns","defined_extensions":[{"name":"ext","types":[{"visibility":"public","relations":[]}]}]}`,
		"extension relation without name":           `{"name":"ns","defined_extensions":[{"name":"ext","types":[{"name":{"kind":"literal","value":"t"},"visibility":"public","relations":[{"visibility":"public","body":{"kind":"self","types":[{"name":"x"}]}}]}]}]}`,
		"null segment in templated dynamic name":    `{"name":"ns","defined_extensions":[{"name":"ext","types":[{"name":{"kind":"template","segments":[null]},"visibility":"public","relations":[]}]}]}`,
		"null type reference in dynamic body":       extBody(`{"kind":"self","types":[null]}`),
		"dynamic reference without relation":        extBody(`{"kind":"reference"}`),
		"dynamic nested reference without relation": extBody(`{"kind":"nested_reference"}`),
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

func TestNilReceiversReturnError(t *testing.T) {
	_, err := (*Namespace)(nil).ToSemantic()
	assert.Error(t, err)

	_, err = (*Type)(nil).ToSemantic(nil)
	assert.Error(t, err)

	_, err = (*Relation)(nil).ToSemantic(nil)
	assert.Error(t, err)

	_, err = (*RelationBody)(nil).ToSemantic()
	assert.Error(t, err)

	_, err = (*ExtensionDefinition)(nil).ToSemantic()
	assert.Error(t, err)

	_, err = (*DynamicType)(nil).ToSemantic()
	assert.Error(t, err)

	_, err = (*DynamicRelation)(nil).ToSemantic()
	assert.Error(t, err)

	_, err = (*DynamicRelationBody)(nil).ToSemantic()
	assert.Error(t, err)

	_, err = (*DynamicName)(nil).ToSemantic()
	assert.Error(t, err)
}

func TestLoadFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ns.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"name":"rbac"}`), 0644))

	ns, err := LoadFile(path)
	require.NoError(t, err)
	assert.Equal(t, "rbac", ns.Name)

	_, err = LoadFile(filepath.Join(t.TempDir(), "missing.json"))
	assert.Error(t, err)
}
