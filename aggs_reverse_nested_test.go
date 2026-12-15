package osquery

import "testing"

func TestReverseNestedAggs(t *testing.T) {
	runMapTests(t, []mapTest{
		{
			"reverse_nested agg: to root",
			ReverseNestedAgg("to_root"),
			map[string]any{
				"reverse_nested": map[string]any{},
			},
		},
		{
			"reverse_nested agg: with path and aggs",
			ReverseNestedAgg("to_author").
				Path("authors").
				Aggs(TermsAgg("tags", "tags")),
			map[string]any{
				"reverse_nested": map[string]any{
					"path": "authors",
				},
				"aggs": map[string]any{
					"tags": map[string]any{
						"terms": map[string]any{
							"field": "tags",
						},
					},
				},
			},
		},
	})
}
