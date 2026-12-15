package osquery

// ReverseNestedAggregation represents an aggregation of type "reverse_nested",
// as described in https://docs.opensearch.org/latest/aggregations/bucket/reverse-nested/
type ReverseNestedAggregation struct {
	name string
	path string
	aggs []Aggregation
}

// ReverseNestedAgg creates a new aggregation of type "reverse_nested". Without
// a path, it joins back to the root document.
func ReverseNestedAgg(name string) *ReverseNestedAggregation {
	return &ReverseNestedAggregation{
		name: name,
	}
}

// Name returns the name of the aggregation.
func (agg *ReverseNestedAggregation) Name() string {
	return agg.name
}

// Path sets the nested object to join back to.
func (agg *ReverseNestedAggregation) Path(p string) *ReverseNestedAggregation {
	agg.path = p
	return agg
}

// Aggs sets sub-aggregations for the aggregation.
func (agg *ReverseNestedAggregation) Aggs(aggs ...Aggregation) *ReverseNestedAggregation {
	agg.aggs = aggs
	return agg
}

// Map returns a map representation of the aggregation, thus implementing the
// Mappable interface.
func (agg *ReverseNestedAggregation) Map() map[string]any {
	innerMap := map[string]any{}
	if agg.path != "" {
		innerMap["path"] = agg.path
	}

	outerMap := map[string]any{
		"reverse_nested": innerMap,
	}
	if len(agg.aggs) > 0 {
		subAggs := make(map[string]map[string]any)
		for _, sub := range agg.aggs {
			subAggs[sub.Name()] = sub.Map()
		}
		outerMap["aggs"] = subAggs
	}

	return outerMap
}
