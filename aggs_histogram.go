package osquery

// HistogramAggregation represents an aggregation of type "histogram", as
// described in https://docs.opensearch.org/latest/aggregations/bucket/histogram/
type HistogramAggregation struct {
	name        string
	field       string
	interval    float64
	offset      *float64
	minDocCount *uint64
	aggs        []Aggregation
}

// HistogramAgg creates a new aggregation of type "histogram" on the provided
// field, with buckets of the provided interval.
func HistogramAgg(name string, field string, interval float64) *HistogramAggregation {
	return &HistogramAggregation{
		name:     name,
		field:    field,
		interval: interval,
	}
}

// Name returns the name of the aggregation.
func (agg *HistogramAggregation) Name() string {
	return agg.name
}

// Offset shifts the bucket boundaries by the provided value.
func (agg *HistogramAggregation) Offset(offset float64) *HistogramAggregation {
	agg.offset = &offset
	return agg
}

// MinDocCount sets the minimum number of documents a bucket needs to be returned.
func (agg *HistogramAggregation) MinDocCount(n uint64) *HistogramAggregation {
	agg.minDocCount = &n
	return agg
}

// Aggs sets sub-aggregations for the aggregation.
func (agg *HistogramAggregation) Aggs(aggs ...Aggregation) *HistogramAggregation {
	agg.aggs = aggs
	return agg
}

// Map returns a map representation of the aggregation, thus implementing the
// Mappable interface.
func (agg *HistogramAggregation) Map() map[string]any {
	innerMap := map[string]any{
		"field":    agg.field,
		"interval": agg.interval,
	}
	if agg.offset != nil {
		innerMap["offset"] = *agg.offset
	}
	if agg.minDocCount != nil {
		innerMap["min_doc_count"] = *agg.minDocCount
	}

	outerMap := map[string]any{
		"histogram": innerMap,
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
