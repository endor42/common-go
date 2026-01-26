package data

import (
	"testing"
)

// TestFilterToString tests the ToString method
func TestFilterToString(t *testing.T) {
	tests := []struct {
		name     string
		filter   Filter
		expected string
	}{
		{
			name: "Empty filter",
			filter: Filter{
				Logic:    FilterLogicIntersection,
				Criteria: []Criterion{},
				Filters:  []*Filter{},
			},
			expected: "AND--",
		},
		{
			name: "Filter with single criterion",
			filter: Filter{
				Logic: FilterLogicIntersection,
				Criteria: []Criterion{
					StringCriterion{
						Logic:    CriterionLogicIntersection,
						Key:      "name",
						Operator: CriterionOpEq,
						Type:     CriterionTypeValue,
						Value:    "John",
					},
				},
				Filters: []*Filter{},
			},
			expected: "AND-AND-name-eq-value-John-",
		},
		{
			name: "Filter with multiple criteria",
			filter: Filter{
				Logic: FilterLogicIntersection,
				Criteria: []Criterion{
					StringCriterion{
						Logic:    CriterionLogicIntersection,
						Key:      "name",
						Operator: CriterionOpEq,
						Type:     CriterionTypeValue,
						Value:    "John",
					},
					StringCriterion{
						Logic:    CriterionLogicUnion,
						Key:      "age",
						Operator: CriterionOpGt,
						Type:     CriterionTypeValue,
						Value:    "18",
					},
				},
				Filters: []*Filter{},
			},
			expected: "AND-AND-name-eq-value-John,OR-age-gt-value-18-",
		},
		{
			name: "Filter with OR logic",
			filter: Filter{
				Logic: FilterLogicUnion,
				Criteria: []Criterion{
					StringCriterion{
						Logic:    CriterionLogicUnion,
						Key:      "status",
						Operator: CriterionOpEq,
						Type:     CriterionTypeValue,
						Value:    "active",
					},
				},
				Filters: []*Filter{},
			},
			expected: "OR-OR-status-eq-value-active-",
		},
		{
			name: "Filter with hyphens in values",
			filter: Filter{
				Logic: FilterLogicIntersection,
				Criteria: []Criterion{
					StringCriterion{
						Logic:    CriterionLogicIntersection,
						Key:      "user-name",
						Operator: CriterionOpEq,
						Type:     CriterionTypeValue,
						Value:    "john-doe",
					},
				},
				Filters: []*Filter{},
			},
			expected: "AND-AND-user-name-eq-value-john-doe-",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.filter.ToString()
			if result != tt.expected {
				t.Errorf("ToString() = '%s', expected '%s'", result, tt.expected)
			}
		})
	}
}

// TestFiltersToStrings tests the FiltersToStrings helper function
func TestFiltersToStrings(t *testing.T) {
	tests := []struct {
		name     string
		filters  []*Filter
		expected []string
	}{
		{
			name:     "Empty slice",
			filters:  []*Filter{},
			expected: []string{},
		},
		{
			name: "Single filter",
			filters: []*Filter{
				{
					Logic: FilterLogicIntersection,
					Criteria: []Criterion{
						StringCriterion{
							Logic:    CriterionLogicIntersection,
							Key:      "name",
							Operator: CriterionOpEq,
							Type:     CriterionTypeValue,
							Value:    "John",
						},
					},
					Filters: []*Filter{},
				},
			},
			expected: []string{"AND-AND-name-eq-value-John-"},
		},
		{
			name: "Multiple filters",
			filters: []*Filter{
				{
					Logic: FilterLogicIntersection,
					Criteria: []Criterion{
						StringCriterion{
							Logic:    CriterionLogicIntersection,
							Key:      "name",
							Operator: CriterionOpEq,
							Type:     CriterionTypeValue,
							Value:    "John",
						},
					},
					Filters: []*Filter{},
				},
				{
					Logic: FilterLogicUnion,
					Criteria: []Criterion{
						StringCriterion{
							Logic:    CriterionLogicUnion,
							Key:      "age",
							Operator: CriterionOpGt,
							Type:     CriterionTypeValue,
							Value:    "18",
						},
					},
					Filters: []*Filter{},
				},
			},
			expected: []string{"AND-AND-name-eq-value-John-", "OR-OR-age-gt-value-18-"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FiltersToStrings(tt.filters)

			if len(result) != len(tt.expected) {
				t.Errorf("FiltersToStrings() returned %d items, expected %d", len(result), len(tt.expected))
				return
			}

			for i, expected := range tt.expected {
				if result[i] != expected {
					t.Errorf("FiltersToStrings()[%d] = '%s', expected '%s'", i, result[i], expected)
				}
			}
		})
	}
}

// TestFiltersToMap tests the FiltersToMap helper function
func TestFiltersToMap(t *testing.T) {
	tests := []struct {
		name     string
		filters  []*Filter
		expected map[string]string
	}{
		{
			name:     "Empty slice",
			filters:  []*Filter{},
			expected: map[string]string{},
		},
		{
			name: "Single filter",
			filters: []*Filter{
				{
					Logic: FilterLogicIntersection,
					Criteria: []Criterion{
						StringCriterion{
							Logic:    CriterionLogicIntersection,
							Key:      "name",
							Operator: CriterionOpEq,
							Type:     CriterionTypeValue,
							Value:    "John",
						},
					},
					Filters: []*Filter{},
				},
			},
			expected: map[string]string{
				"filter_0": "AND-AND-name-eq-value-John-",
			},
		},
		{
			name: "Multiple filters",
			filters: []*Filter{
				{
					Logic: FilterLogicIntersection,
					Criteria: []Criterion{
						StringCriterion{
							Logic:    CriterionLogicIntersection,
							Key:      "name",
							Operator: CriterionOpEq,
							Type:     CriterionTypeValue,
							Value:    "John",
						},
					},
					Filters: []*Filter{},
				},
				{
					Logic: FilterLogicUnion,
					Criteria: []Criterion{
						StringCriterion{
							Logic:    CriterionLogicUnion,
							Key:      "age",
							Operator: CriterionOpGt,
							Type:     CriterionTypeValue,
							Value:    "18",
						},
					},
					Filters: []*Filter{},
				},
			},
			expected: map[string]string{
				"filter_0": "AND-AND-name-eq-value-John-",
				"filter_1": "OR-OR-age-gt-value-18-",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := FiltersToMap(tt.filters)

			if len(result) != len(tt.expected) {
				t.Errorf("FiltersToMap() returned %d items, expected %d", len(result), len(tt.expected))
				return
			}

			for key, expected := range tt.expected {
				if result[key] != expected {
					t.Errorf("FiltersToMap()[%s] = '%s', expected '%s'", key, result[key], expected)
				}
			}
		})
	}
}
