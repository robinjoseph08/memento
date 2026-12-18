package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// testdata/openapi-*.json are excerpts of Immich's official
// open-api/immich-openapi-specs.json for v3.2.1 (OpenAPI 3.0) and v4.0.0
// (OpenAPI 3.1), with prose and unrelated operations omitted. They are test
// input only; production adapter types are never generated from them.
func TestOpenAPIPreflight(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, release, from, to, failure string }{
		{name: "official contract"},
		{name: "official 3.1 contract", release: "v4.0.0"},
		{name: "3.1 nullable type changed", release: "v4.0.0", from: `"duration": {\n            "type": ["integer", "null"]`, to: `"duration": {\n            "type": ["string", "null"]`, failure: "duration"},
		{name: "3.1 ambiguous type", release: "v4.0.0", from: `"duration": {\n            "type": ["integer", "null"]`, to: `"duration": {\n            "type": ["integer", "string"]`, failure: "duration requires integer, got integer|string"},
		{name: "3.1 nullable reference replaced", release: "v4.0.0", from: `"$ref": "#/components/schemas/AssetStackResponseDto"`, to: `"type": "string"`, failure: "stack"},
		{name: "response replaced", from: `"$ref": "#/components/schemas/ServerVersionResponseDto"`, to: `"$ref": "#/components/schemas/AlbumResponseDto"`, failure: "/server/version"},
		{name: "endpoint removed", from: `"/faces":`, to: `"/faces-removed":`, failure: "/faces"},
		{name: "field removed", from: `"localDateTime": {`, to: `"renamedLocalDateTime": {`, failure: "localDateTime"},
		{name: "incompatible type", from: `"duration": {\n            "nullable": true,\n            "type": "integer"`, to: `"duration": {\n            "nullable": true,\n            "type": "string"`, failure: "duration"},
		{name: "new required search input", from: `"MetadataSearchDto": {`, to: `"MetadataSearchDto": {"required":["newRequiredInput"],`, failure: "newRequiredInput"},
		{name: "wrong release", from: `"version": "3.2.1"`, to: `"version": "3.1.0"`, failure: "version"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			release := cmp.Or(tc.release, "v3.2.1")
			data, err := os.ReadFile("testdata/openapi-" + strings.TrimPrefix(release, "v") + ".json")
			require.NoError(t, err)
			if tc.from != "" {
				from := bytes.ReplaceAll([]byte(tc.from), []byte(`\n`), []byte("\n"))
				to := bytes.ReplaceAll([]byte(tc.to), []byte(`\n`), []byte("\n"))
				require.Contains(t, string(data), string(from))
				data = bytes.Replace(data, from, to, 1)
			}
			require.True(t, json.Valid(data))
			err = CheckOpenAPI(bytes.NewReader(data), release)
			if tc.failure == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.failure)
			}
		})
	}
}
