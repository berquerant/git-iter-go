package tool_test

import (
	"encoding/json"
	"testing"

	"github.com/berquerant/git-iter-go/internal/mcp/tool"
	"github.com/google/jsonschema-go/jsonschema"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNormalizeSchemaEdgeCases(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		setup func() *jsonschema.Schema
		check func(t *testing.T, s *jsonschema.Schema)
	}{
		{
			name:  "nil schema is no-op",
			setup: func() *jsonschema.Schema { return nil },
			check: func(t *testing.T, s *jsonschema.Schema) {
				t.Helper()
				assert.Nil(t, s)
			},
		},
		{
			name: "single element Types collapses to Type",
			setup: func() *jsonschema.Schema {
				return &jsonschema.Schema{Types: []string{"string"}}
			},
			check: func(t *testing.T, s *jsonschema.Schema) {
				t.Helper()
				assert.Equal(t, "string", s.Type)
				assert.Nil(t, s.Types)
				assert.Nil(t, s.AnyOf)
			},
		},
		{
			name: "existing anyOf is preserved without overwriting",
			setup: func() *jsonschema.Schema {
				return &jsonschema.Schema{
					Types: []string{"null", "string"},
					AnyOf: []*jsonschema.Schema{{Type: "string"}, {Type: "number"}},
				}
			},
			check: func(t *testing.T, s *jsonschema.Schema) {
				t.Helper()
				assert.Equal(t, []*jsonschema.Schema{{Type: "string"}, {Type: "number"}}, s.AnyOf)
				assert.Equal(t, []string{"null", "string"}, s.Types)
			},
		},
		{
			name: "cyclic schema terminates safely",
			setup: func() *jsonschema.Schema {
				s := &jsonschema.Schema{Types: []string{"null", "object"}}
				s.Properties = map[string]*jsonschema.Schema{"self": s}
				return s
			},
			check: func(t *testing.T, s *jsonschema.Schema) {
				t.Helper()
				assert.Len(t, s.AnyOf, 2)
				assert.Equal(t, "null", s.AnyOf[0].Type)
				assert.Equal(t, "object", s.AnyOf[1].Type)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			s := tc.setup()
			assert.NotPanics(t, func() {
				tool.NormalizeSchema(s)
			})
			tc.check(t, s)
		})
	}
}

func TestNormalizeSchemaSplitsNullableTypes(t *testing.T) {
	t.Parallel()

	s := &jsonschema.Schema{
		Type: "object",
		Properties: map[string]*jsonschema.Schema{
			"tags": {
				Title:       "Tags",
				Description: "List of tags",
				Types:       []string{"null", "array"},
				Items:       &jsonschema.Schema{Type: "string"},
			},
			"nested": {
				Description: "Nested object",
				Types:       []string{"null", "object"},
				Properties: map[string]*jsonschema.Schema{
					"count": {
						Description: "Optional count",
						Types:       []string{"null", "integer"},
					},
				},
			},
		},
	}

	tool.NormalizeSchema(s)

	raw, err := json.Marshal(s)
	require.NoError(t, err)

	var got map[string]any
	require.NoError(t, json.Unmarshal(raw, &got))

	props := got["properties"].(map[string]any)
	tags := props["tags"].(map[string]any)
	assert.Equal(t, "Tags", tags["title"])
	assert.Equal(t, "List of tags", tags["description"])
	assert.Nil(t, tags["type"])
	assert.Nil(t, tags["items"])
	assert.Equal(t, []any{
		map[string]any{"type": "null"},
		map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
	}, tags["anyOf"])

	nested := props["nested"].(map[string]any)
	assert.Equal(t, "Nested object", nested["description"])
	nestedObj := nested["anyOf"].([]any)[1].(map[string]any)
	count := nestedObj["properties"].(map[string]any)["count"].(map[string]any)
	assert.Equal(t, "Optional count", count["description"])
	assert.Nil(t, count["type"])
	assert.Equal(t, []any{
		map[string]any{"type": "null"},
		map[string]any{"type": "integer"},
	}, count["anyOf"])
}

func TestNormalizeSchemaValidation(t *testing.T) {
	t.Parallel()

	s := &jsonschema.Schema{
		Type: "object",
		Properties: map[string]*jsonschema.Schema{
			"items": {
				Types: []string{"null", "array"},
				Items: &jsonschema.Schema{Type: "string"},
			},
		},
	}
	tool.NormalizeSchema(s)
	resolved, err := s.Resolve(&jsonschema.ResolveOptions{ValidateDefaults: true})
	require.NoError(t, err)

	assert.NoError(t, resolved.Validate(map[string]any{"items": nil}))
	assert.NoError(t, resolved.Validate(map[string]any{"items": []any{"a", "b"}}))
	assert.Error(t, resolved.Validate(map[string]any{"items": "not-an-array"}))
	assert.Error(t, resolved.Validate(map[string]any{"items": []any{123}}))
}
