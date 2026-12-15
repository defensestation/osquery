package osquery

// FunctionScoreQuery represents a compound query of type "function_score", as
// described in https://docs.opensearch.org/latest/query-dsl/compound/function-score/
type FunctionScoreQuery struct {
	query     Mappable
	functions []Mappable
	boostMode string
	scoreMode string
	maxBoost  *float32
	minScore  *float32
	boost     *float32
}

// FunctionScore creates a new query of type "function_score" with the
// provided query.
func FunctionScore(query Mappable) *FunctionScoreQuery {
	return &FunctionScoreQuery{query: query}
}

// Functions appends scoring functions, such as RandomScore or
// FunctionScriptScore.
func (q *FunctionScoreQuery) Functions(functions ...Mappable) *FunctionScoreQuery {
	q.functions = append(q.functions, functions...)
	return q
}

// BoostMode sets how the function score combines with the query score.
func (q *FunctionScoreQuery) BoostMode(mode string) *FunctionScoreQuery {
	q.boostMode = mode
	return q
}

// ScoreMode sets how the scores of the functions combine.
func (q *FunctionScoreQuery) ScoreMode(mode string) *FunctionScoreQuery {
	q.scoreMode = mode
	return q
}

// MaxBoost sets the maximum score the functions can produce.
func (q *FunctionScoreQuery) MaxBoost(maxBoost float32) *FunctionScoreQuery {
	q.maxBoost = &maxBoost
	return q
}

// MinScore excludes documents that score below the provided value.
func (q *FunctionScoreQuery) MinScore(minScore float32) *FunctionScoreQuery {
	q.minScore = &minScore
	return q
}

// Boost sets the boost value of the query.
func (q *FunctionScoreQuery) Boost(boost float32) *FunctionScoreQuery {
	q.boost = &boost
	return q
}

// Map returns a map representation of the query, thus implementing the
// Mappable interface.
func (q *FunctionScoreQuery) Map() map[string]any {
	innerMap := make(map[string]any)
	if q.query != nil {
		innerMap["query"] = q.query.Map()
	}
	if len(q.functions) > 0 {
		functions := make([]map[string]any, len(q.functions))
		for i, f := range q.functions {
			functions[i] = f.Map()
		}
		innerMap["functions"] = functions
	}
	if q.boostMode != "" {
		innerMap["boost_mode"] = q.boostMode
	}
	if q.scoreMode != "" {
		innerMap["score_mode"] = q.scoreMode
	}
	if q.maxBoost != nil {
		innerMap["max_boost"] = *q.maxBoost
	}
	if q.minScore != nil {
		innerMap["min_score"] = *q.minScore
	}
	if q.boost != nil {
		innerMap["boost"] = *q.boost
	}

	return map[string]any{
		"function_score": innerMap,
	}
}

// RandomScoreFunction represents a "random_score" function for a
// FunctionScoreQuery.
type RandomScoreFunction struct {
	seed  *int64
	field string
}

// RandomScore creates a new "random_score" function.
func RandomScore() *RandomScoreFunction {
	return &RandomScoreFunction{}
}

// Seed sets the seed, for reproducible scores.
func (f *RandomScoreFunction) Seed(seed int64) *RandomScoreFunction {
	f.seed = &seed
	return f
}

// Field sets the field the seed is combined with.
func (f *RandomScoreFunction) Field(field string) *RandomScoreFunction {
	f.field = field
	return f
}

// Map returns a map representation of the function, thus implementing the
// Mappable interface.
func (f *RandomScoreFunction) Map() map[string]any {
	innerMap := make(map[string]any)
	if f.seed != nil {
		innerMap["seed"] = *f.seed
	}
	if f.field != "" {
		innerMap["field"] = f.field
	}

	return map[string]any{
		"random_score": innerMap,
	}
}

// ScriptScoreFunction represents a "script_score" function for a
// FunctionScoreQuery.
type ScriptScoreFunction struct {
	script *ScriptField
}

// FunctionScriptScore creates a new "script_score" function with the provided
// script.
func FunctionScriptScore(script *ScriptField) *ScriptScoreFunction {
	return &ScriptScoreFunction{script: script}
}

// Map returns a map representation of the function, thus implementing the
// Mappable interface.
func (f *ScriptScoreFunction) Map() map[string]any {
	return map[string]any{
		"script_score": f.script.Map(),
	}
}
