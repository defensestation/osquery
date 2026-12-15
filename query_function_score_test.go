package osquery

import "testing"

func TestFunctionScore(t *testing.T) {
	runMapTests(t, []mapTest{
		{
			"function_score: query only",
			FunctionScore(Term("status", "active")),
			map[string]any{
				"function_score": map[string]any{
					"query": map[string]any{
						"term": map[string]any{
							"status": map[string]any{
								"value": "active",
							},
						},
					},
				},
			},
		},
		{
			"function_score: all options",
			FunctionScore(MatchAll()).
				Functions(
					RandomScore().Seed(42).Field("_seq_no"),
					FunctionScriptScore(Script("").Source("doc['likes'].value * 2")),
				).
				BoostMode("multiply").
				ScoreMode("sum").
				MaxBoost(10).
				MinScore(1.5).
				Boost(2),
			map[string]any{
				"function_score": map[string]any{
					"query": map[string]any{
						"match_all": map[string]any{},
					},
					"functions": []map[string]any{
						{
							"random_score": map[string]any{
								"seed":  42,
								"field": "_seq_no",
							},
						},
						{
							"script_score": map[string]any{
								"script": map[string]any{
									"source": "doc['likes'].value * 2",
								},
							},
						},
					},
					"boost_mode": "multiply",
					"score_mode": "sum",
					"max_boost":  10,
					"min_score":  1.5,
					"boost":      2,
				},
			},
		},
		{
			"random_score: empty",
			RandomScore(),
			map[string]any{
				"random_score": map[string]any{},
			},
		},
	})
}
