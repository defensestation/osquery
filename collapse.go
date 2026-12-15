package osquery

// Collapse represents field collapsing in a search request, as described in
// https://docs.opensearch.org/latest/search-plugins/collapse-search/
type Collapse struct {
	field string
}

// CollapseField creates a new Collapse on the provided field.
func CollapseField(field string) *Collapse {
	return &Collapse{field: field}
}

// Map returns a map representation of the collapse, thus implementing the
// Mappable interface.
func (c *Collapse) Map() map[string]any {
	return map[string]any{
		"field": c.field,
	}
}
