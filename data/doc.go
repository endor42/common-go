// Package data provides filtering, sorting, and querying capabilities for data collections.
//
// # Overview
//
// This package offers three main components:
//   - Criterion: Individual filter conditions (e.g., "name equals Bob")
//   - Sort: Sorting specifications (e.g., "sort by price descending")
//   - Filter: Complex filter expressions combining multiple criteria
//
// # Quick Start - Criterion
//
// Create simple filter conditions:
//
//	// Find all people named Bob
//	c, _ := data.NewStringCriterion("name", data.CriterionOpEq, "Bob")
//	// Result: "AND-name-eq-value-Bob"
//
//	// Find all cars made by BMW
//	c, _ := data.NewStringCriterion("make", data.CriterionOpEq, "BMW")
//	// Result: "AND-make-eq-value-BMW"
//
//	// Find all products with price greater than 100
//	c, _ := data.NewStringCriterion("price", data.CriterionOpGt, "100")
//	// Result: "AND-price-gt-value-100"
//
// # Quick Start - Sort
//
// Create sorting specifications:
//
//	// Sort by name (ascending)
//	s, _ := data.NewSort("name")
//	// Result: "name-ASC"
//
//	// Sort by price (descending - highest first)
//	s, _ := data.NewSortDesc("price")
//	// Result: "price-DESC"
//
// # Quick Start - Filter
//
// Combine multiple criteria:
//
//	// Find all BMWs with price less than 50000
//	filter := data.NewFilter()
//	filter.Criteria = []data.Criterion{
//	    data.NewStringCriterion("make", data.CriterionOpEq, "BMW"),
//	    data.NewStringCriterion("price", data.CriterionOpLt, "50000"),
//	}
//	// SQL equivalent: WHERE make = 'BMW' AND price < 50000
//
// # Complex Example - Car Dealership Search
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
//
//	// Sort by price descending (most expensive first)
//	sort, _ := data.NewSortDesc("price")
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
//
//	// Sort by price ascending (cheapest first)
//	sort, _ := data.NewSort("price")
//
// # String Format
//
// All components use a hyphen-separated string format:
//
// Criterion: {logic}-{key}-{operator}-{type}-{value}
//   - Example: "AND-name-eq-value-Bob"
//   - Example: "OR-make-eq-value-BMW"
//
// Sort: {field}-{direction}
//   - Example: "name-ASC"
//   - Example: "price-DESC"
//
// # Case Sensitivity
//
// Parsing is case-insensitive except for values:
//   - "AND-name-eq-value-Bob" == "and-NAME-EQ-value-Bob" (same criterion)
//   - "AND-name-eq-value-Bob" != "AND-name-eq-value-bob" (different value)
//   - "name-ASC" == "name-asc" (same sort)
//
// # Operators
//
// Common operators:
//   - eq/eqi: equals (case sensitive/insensitive)
//   - ne/nei: not equals (case sensitive/insensitive)
//   - gt/ge: greater than / greater than or equal
//   - lt/le: less than / less than or equal
//   - inc/inci: includes/contains (case sensitive/insensitive)
//   - begins/beginsi: begins with (case sensitive/insensitive)
//   - in/ini: in list (case sensitive/insensitive)
//
// See CriterionOp* constants for the full list.
package data

