package osquery

import "testing"

func TestHistogramAggs(t *testing.T) {
	runMapTests(t, []mapTest{
		{
			"histogram agg: simple",
			HistogramAgg("prices", "price", 50),
			map[string]any{
				"histogram": map[string]any{
					"field":    "price",
					"interval": 50,
				},
			},
		},
		{
			"histogram agg: all options",
			HistogramAgg("prices", "price", 50).
				Offset(10).
				MinDocCount(1).
				Aggs(Avg("avg_rating", "rating")),
			map[string]any{
				"histogram": map[string]any{
					"field":         "price",
					"interval":      50,
					"offset":        10,
					"min_doc_count": 1,
				},
				"aggs": map[string]any{
					"avg_rating": map[string]any{
						"avg": map[string]any{
							"field": "rating",
						},
					},
				},
			},
		},
	})
}
