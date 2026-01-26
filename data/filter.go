package data

import (
	"fmt"
	"strings"
)

const (
	FilterLogicIntersection = "AND" // All conditions must be true
	FilterLogicUnion        = "OR"  // At least one condition must be true
)

// Filter represents a complex filter expression combining multiple criteria.
//
// A filter is a tree structure that can contain:
//   - Criteria: Individual filter conditions
//   - Filters: Nested filter groups
//   - Logic: How to combine them (AND/OR)
//
// # Simple Example - Car Search
//
// Find all BMWs with price less than 50000:
//
//	filter := data.NewFilter() // AND logic by default
//	filter.Criteria = []data.Criterion{
//	    data.NewStringCriterion("make", data.CriterionOpEq, "BMW"),
//	    data.NewStringCriterion("price", data.CriterionOpLt, "50000"),
//	}
//	// SQL: WHERE make = 'BMW' AND price < 50000
//
// # Complex Example - Luxury Car Search
//
// Find luxury cars: (BMW OR Mercedes) AND (price > 40000) AND (year >= 2020)
//
//	// Create filter for luxury brands (BMW OR Mercedes)
//	luxuryBrands := data.Filter{
//	    Logic: data.FilterLogicUnion, // OR
//	    Criteria: []data.Criterion{
//	        data.NewStringCriterionOr("make", data.CriterionOpEq, "BMW"),
//	        data.NewStringCriterionOr("make", data.CriterionOpEq, "Mercedes"),
//	    },
//	}
//
//	// Create main filter combining all conditions
//	mainFilter := data.NewFilter() // AND logic by default
//	mainFilter.Filters = []data.Filter{luxuryBrands}
//	mainFilter.Criteria = []data.Criterion{
//	    data.NewStringCriterion("price", data.CriterionOpGt, "40000"),
//	    data.NewStringCriterion("year", data.CriterionOpGe, "2020"),
//	}
//	// SQL: WHERE (make = 'BMW' OR make = 'Mercedes') AND price > 40000 AND year >= 2020
//
// # Complex Example - Real Estate Search
//
// Find properties: (city = "New York" OR city = "Boston") AND (bedrooms >= 3) AND (price <= 1000000)
//
//	// Cities filter (New York OR Boston)
//	cities := data.Filter{
//	    Logic: data.FilterLogicUnion,
//	    Criteria: []data.Criterion{
//	        data.NewStringCriterionOr("city", data.CriterionOpEq, "New York"),
//	        data.NewStringCriterionOr("city", data.CriterionOpEq, "Boston"),
//	    },
//	}
//
//	// Main filter
//	propertyFilter := data.NewFilter()
//	propertyFilter.Filters = []data.Filter{cities}
//	propertyFilter.Criteria = []data.Criterion{
//	    data.NewStringCriterion("bedrooms", data.CriterionOpGe, "3"),
//	    data.NewStringCriterion("price", data.CriterionOpLe, "1000000"),
//	}
//	// SQL: WHERE (city = 'New York' OR city = 'Boston') AND bedrooms >= 3 AND price <= 1000000
//
// # Complex Example - Job Search
//
// Find jobs: (title contains "Engineer" OR title contains "Developer") AND (salary >= 100000) AND (remote = true)
//
//	// Job titles filter
//	jobTitles := data.Filter{
//	    Logic: data.FilterLogicUnion,
//	    Criteria: []data.Criterion{
//	        data.NewStringCriterionOr("title", data.CriterionOpInci, "Engineer"),
//	        data.NewStringCriterionOr("title", data.CriterionOpInci, "Developer"),
//	    },
//	}
//
//	// Main filter
//	jobFilter := data.NewFilter()
//	jobFilter.Filters = []data.Filter{jobTitles}
//	jobFilter.Criteria = []data.Criterion{
//	    data.NewStringCriterion("salary", data.CriterionOpGe, "100000"),
//	    data.NewStringCriterion("remote", data.CriterionOpEq, "true"),
//	}
//	// SQL: WHERE (title ILIKE '%Engineer%' OR title ILIKE '%Developer%') AND salary >= 100000 AND remote = true
type Filter struct {
	Logic    string      // "AND" or "OR" - how to combine Criteria and Filters
	Criteria []Criterion // Individual filter conditions
	Filters  []*Filter   // Nested filter groups for complex expressions
}

// NewFilter creates a new Filter with default AND logic and initialized slices.
//
// Example:
//
//	filter := data.NewFilter()
//	filter.Criteria = []data.Criterion{
//	    data.NewStringCriterion("status", data.CriterionOpEq, "active"),
//	    data.NewStringCriterion("verified", data.CriterionOpEq, "true"),
//	}
//	// Results in: status = 'active' AND verified = true
func NewFilter() *Filter {
	return &Filter{
		Logic:    FilterLogicIntersection,
		Criteria: make([]Criterion, 0),
		Filters:  make([]*Filter, 0),
	}
}

// ToString returns the string representation of the filter
// Format: {logic}-{criteria1,criteria2,...}-{filters1,filters2,...}
func (f Filter) ToString() string {
	return f.Logic + "-" + strings.Join(CriteriaToStrings(f.Criteria), ",") + "-" + strings.Join(FiltersToStrings(f.Filters), ",")
}

// FiltersToStrings returns the string representations of the filters
// Format: {logic}-{criteria1,criteria2,...}-{filters1,filters2,...}
func FiltersToStrings(filters []*Filter) []string {
	result := make([]string, len(filters))
	for i, filter := range filters {
		result[i] = filter.ToString()
	}
	return result
}

func FiltersToMap(filters []*Filter) map[string]string {
	result := make(map[string]string)
	for i, filter := range filters {
		key := fmt.Sprintf("filter_%d", i)
		result[key] = filter.ToString()
	}
	return result
}
