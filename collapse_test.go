package osquery

import "testing"

func TestCollapse(t *testing.T) {
	runMapTests(t, []mapTest{
		{
			"collapse on its own",
			CollapseField("user_id"),
			map[string]any{
				"field": "user_id",
			},
		},
		{
			"search with collapse",
			Search().Query(MatchAll()).Collapse(CollapseField("user_id")),
			map[string]any{
				"query": map[string]any{
					"match_all": map[string]any{},
				},
				"collapse": map[string]any{
					"field": "user_id",
				},
			},
		},
	})
}
