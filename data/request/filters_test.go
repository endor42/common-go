package request

import (
	"net/http/httptest"
	"testing"

	"github.com/endor42/common-go/data"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestFiltersFromRequest_NoFilterParameters(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.True(t, filters.IsEmpty())
	assert.Equal(t, 0, filters.Count())
	assert.Empty(t, filters.GetFilters())
}

func TestFiltersFromRequest_SingleUnnamedFilter(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=and-make-eq-value-BMW", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.False(t, filters.IsEmpty())
	assert.Equal(t, 1, filters.Count())

	items := filters.GetItems()
	assert.Len(t, items, 1)
	assert.Equal(t, "000000000", items[0].Name)
	assert.NotNil(t, items[0].Filter)
	assert.Len(t, items[0].Filter.Criteria, 1)

	criterion := items[0].Filter.Criteria[0]
	assert.Equal(t, "AND", criterion.GetLogic())
	assert.Equal(t, "make", criterion.GetKey())
	assert.Equal(t, "eq", criterion.GetOperator())
	assert.Equal(t, "value", criterion.GetType())
	assert.Equal(t, "BMW", criterion.GetValue())
}

func TestFiltersFromRequest_MultipleUnnamedFilters(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=and-make-eq-value-BMW&filters[]=or-year-ge-value-2020", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.Equal(t, 2, filters.Count())

	items := filters.GetItems()
	assert.Len(t, items, 2)

	// First filter
	assert.Equal(t, "000000000", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 1)
	assert.Equal(t, "make", items[0].Filter.Criteria[0].GetKey())
	assert.Equal(t, "BMW", items[0].Filter.Criteria[0].GetValue())

	// Second filter
	assert.Equal(t, "000000001", items[1].Name)
	assert.Len(t, items[1].Filter.Criteria, 1)
	assert.Equal(t, "year", items[1].Filter.Criteria[0].GetKey())
	assert.Equal(t, "2020", items[1].Filter.Criteria[0].GetValue())
}

func TestFiltersFromRequest_SingleNamedFilterSingleCriterion(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[cars][]=and-make-eq-value-BMW", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.Equal(t, 1, filters.Count())

	items := filters.GetItems()
	assert.Len(t, items, 1)
	assert.Equal(t, "cars", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 1)

	criterion := items[0].Filter.Criteria[0]
	assert.Equal(t, "AND", criterion.GetLogic())
	assert.Equal(t, "make", criterion.GetKey())
	assert.Equal(t, "eq", criterion.GetOperator())
	assert.Equal(t, "BMW", criterion.GetValue())
}

func TestFiltersFromRequest_SingleNamedFilterMultipleUnnamedCriteria(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[cars][]=and-make-eq-value-BMW&filters[cars][]=and-year-ge-value-2020", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.Equal(t, 1, filters.Count())

	items := filters.GetItems()
	assert.Len(t, items, 1)
	assert.Equal(t, "cars", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 2)

	// First criterion
	assert.Equal(t, "make", items[0].Filter.Criteria[0].GetKey())
	assert.Equal(t, "BMW", items[0].Filter.Criteria[0].GetValue())

	// Second criterion
	assert.Equal(t, "year", items[0].Filter.Criteria[1].GetKey())
	assert.Equal(t, "2020", items[0].Filter.Criteria[1].GetValue())
}

func TestFiltersFromRequest_SingleNamedFilterMultipleNamedCriteria(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[dealers][0]=or-city-eq-value-New+York&filters[dealers][1]=or-city-eq-value-Boston", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.Equal(t, 1, filters.Count())

	items := filters.GetItems()
	assert.Len(t, items, 1)
	assert.Equal(t, "dealers", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 2)

	// Criteria should be sorted alphabetically by index: "0", "1"
	assert.Equal(t, "city", items[0].Filter.Criteria[0].GetKey())
	assert.Equal(t, "New York", items[0].Filter.Criteria[0].GetValue())
	assert.Equal(t, "city", items[0].Filter.Criteria[1].GetKey())
	assert.Equal(t, "Boston", items[0].Filter.Criteria[1].GetValue())
}

func TestFiltersFromRequest_MultipleNamedFilters(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[cars][]=and-make-eq-value-BMW&filters[dealers][]=or-city-eq-value-Boston", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.Equal(t, 2, filters.Count())

	items := filters.GetItems()
	assert.Len(t, items, 2)

	// Filters should be sorted alphabetically: "cars", "dealers"
	assert.Equal(t, "cars", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 1)
	assert.Equal(t, "make", items[0].Filter.Criteria[0].GetKey())

	assert.Equal(t, "dealers", items[1].Name)
	assert.Len(t, items[1].Filter.Criteria, 1)
	assert.Equal(t, "city", items[1].Filter.Criteria[0].GetKey())
}

func TestFiltersFromRequest_MixedUnnamedAndNamedFilters(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=and-status-eq-value-active&filters[cars][]=and-make-eq-value-BMW&filters[dealers][0]=or-city-eq-value-Boston", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.Equal(t, 3, filters.Count())

	items := filters.GetItems()
	assert.Len(t, items, 3)

	// Filters should be sorted alphabetically: "000000000", "cars", "dealers"
	assert.Equal(t, "000000000", items[0].Name)
	assert.Equal(t, "status", items[0].Filter.Criteria[0].GetKey())

	assert.Equal(t, "cars", items[1].Name)
	assert.Equal(t, "make", items[1].Filter.Criteria[0].GetKey())

	assert.Equal(t, "dealers", items[2].Name)
	assert.Equal(t, "city", items[2].Filter.Criteria[0].GetKey())
}

func TestFiltersFromRequest_MixedNamedAndUnnamedCriteria(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[cars][]=and-make-eq-value-BMW&filters[cars][0]=and-year-ge-value-2020", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.Equal(t, 1, filters.Count())

	items := filters.GetItems()
	assert.Len(t, items, 1)
	assert.Equal(t, "cars", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 2)

	// Criteria should be sorted alphabetically: "0", "000000000"
	assert.Equal(t, "year", items[0].Filter.Criteria[0].GetKey())
	assert.Equal(t, "make", items[0].Filter.Criteria[1].GetKey())
}

func TestFiltersFromRequest_ColonSeparator(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=and:make:eq:value:BMW&filters[]=or:year:ge:value:2020", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.False(t, filters.IsEmpty())
	assert.Equal(t, 2, filters.Count())

	items := filters.GetItems()
	assert.Len(t, items, 2)

	// First filter
	assert.Equal(t, "000000000", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 1)
	assert.Equal(t, "AND", items[0].Filter.Criteria[0].GetLogic())
	assert.Equal(t, "make", items[0].Filter.Criteria[0].GetKey())
	assert.Equal(t, "eq", items[0].Filter.Criteria[0].GetOperator())
	assert.Equal(t, "BMW", items[0].Filter.Criteria[0].GetValue())

	// Second filter
	assert.Equal(t, "000000001", items[1].Name)
	assert.Len(t, items[1].Filter.Criteria, 1)
	assert.Equal(t, "OR", items[1].Filter.Criteria[0].GetLogic())
	assert.Equal(t, "year", items[1].Filter.Criteria[0].GetKey())
	assert.Equal(t, "ge", items[1].Filter.Criteria[0].GetOperator())
	assert.Equal(t, "2020", items[1].Filter.Criteria[0].GetValue())
}

func TestFiltersFromRequest_MixedSeparators(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[cars][]=and-make-eq-value-BMW&filters[cars][]=and:year:ge:value:2020", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.False(t, filters.IsEmpty())
	assert.Equal(t, 1, filters.Count())

	items := filters.GetItems()
	assert.Len(t, items, 1)
	assert.Equal(t, "cars", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 2)

	// First criterion (hyphen separator)
	assert.Equal(t, "make", items[0].Filter.Criteria[0].GetKey())
	assert.Equal(t, "BMW", items[0].Filter.Criteria[0].GetValue())

	// Second criterion (colon separator)
	assert.Equal(t, "year", items[0].Filter.Criteria[1].GetKey())
	assert.Equal(t, "2020", items[0].Filter.Criteria[1].GetValue())
}

func TestFiltersFromRequest_EmptyDirective(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=", nil)

	filters, err := FiltersFromRequest(req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "directive cannot be empty")
	assert.Contains(t, err.Error(), "filters[000000000]")
	assert.NotNil(t, filters)
	assert.True(t, filters.IsEmpty())
}

func TestFiltersFromRequest_InvalidFormat(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=and-make-eq", nil)

	filters, err := FiltersFromRequest(req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid directive format")
	assert.Contains(t, err.Error(), "expected: logic-key-operator-type-value")
	assert.NotNil(t, filters)
	assert.True(t, filters.IsEmpty())
}

func TestFiltersFromRequest_InvalidLogic(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=bad-make-eq-value-BMW", nil)

	filters, err := FiltersFromRequest(req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "part 1 (logic) must be one of")
	assert.Contains(t, err.Error(), "AND, OR")
	assert.Contains(t, err.Error(), `got "bad"`)
	assert.NotNil(t, filters)
	assert.True(t, filters.IsEmpty())
}

func TestFiltersFromRequest_InvalidOperator(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=and-make-invalid-value-BMW", nil)

	filters, err := FiltersFromRequest(req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "part 3 (operator) must be one of")
	assert.Contains(t, err.Error(), `got "invalid"`)
	assert.NotNil(t, filters)
	assert.True(t, filters.IsEmpty())
}

func TestFiltersFromRequest_InvalidType(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=and-make-eq-badtype-BMW", nil)

	filters, err := FiltersFromRequest(req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "part 4 (type) must be one of")
	assert.Contains(t, err.Error(), "value, field")
	assert.Contains(t, err.Error(), `got "badtype"`)
	assert.NotNil(t, filters)
	assert.True(t, filters.IsEmpty())
}

func TestFiltersFromRequest_EmptyKey(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=and--eq-value-BMW", nil)

	filters, err := FiltersFromRequest(req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "part 2 (key) cannot be empty")
	assert.NotNil(t, filters)
	assert.True(t, filters.IsEmpty())
}

func TestFiltersFromRequest_PartialInvalid(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[cars][]=and-make-eq-value-BMW&filters[cars][]=invalid&filters[cars][]=and-year-ge-value-2020", nil)

	filters, err := FiltersFromRequest(req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid directive format")
	assert.NotNil(t, filters)
	assert.False(t, filters.IsEmpty())
	assert.Equal(t, 1, filters.Count())

	// Should have 2 valid criteria (skipped the invalid one)
	items := filters.GetItems()
	assert.Len(t, items, 1)
	assert.Equal(t, "cars", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 2)
	assert.Equal(t, "make", items[0].Filter.Criteria[0].GetKey())
	assert.Equal(t, "year", items[0].Filter.Criteria[1].GetKey())
}

func TestFiltersFromRequest_MultipleInvalid(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[cars][]=&filters[cars][]=bad-make-eq-value-BMW&filters[cars][]=and-make-invalid-value-BMW", nil)

	filters, err := FiltersFromRequest(req)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "directive cannot be empty")
	assert.Contains(t, err.Error(), "part 1 (logic) must be one of")
	assert.Contains(t, err.Error(), "part 3 (operator) must be one of")
	assert.NotNil(t, filters)
	assert.True(t, filters.IsEmpty())
}

func TestFiltersFromRequest_AllInvalidUsesDefaults(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=invalid", nil)

	defaultCriterion, _ := data.NewStringCriterion("status", data.CriterionOpEq, "active")
	defaultFilter := data.NewFilter()
	defaultFilter.Criteria = []data.Criterion{defaultCriterion}
	defaultFilters := map[string]*data.Filter{
		"default": defaultFilter,
	}

	filters, err := FiltersFromRequestWithDefaults(req, defaultFilters, nil)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid directive format")
	assert.NotNil(t, filters)
	assert.Equal(t, 1, filters.Count())

	// Should use defaults
	items := filters.GetItems()
	assert.Len(t, items, 1)
	assert.Equal(t, "default", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 1)
	assert.Equal(t, "status", items[0].Filter.Criteria[0].GetKey())
}

func TestFiltersFromRequestWithDefaults_NoParams(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)

	defaultCriterion, _ := data.NewStringCriterion("status", data.CriterionOpEq, "active")
	defaultFilter := data.NewFilter()
	defaultFilter.Criteria = []data.Criterion{defaultCriterion}
	defaultFilters := map[string]*data.Filter{
		"default": defaultFilter,
	}

	filters, err := FiltersFromRequestWithDefaults(req, defaultFilters, nil)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.Equal(t, 1, filters.Count())

	// Should use defaults
	items := filters.GetItems()
	assert.Len(t, items, 1)
	assert.Equal(t, "default", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 1)
	assert.Equal(t, "status", items[0].Filter.Criteria[0].GetKey())
}

func TestFiltersFromRequestWithDefaults_WithParams(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[]=and-make-eq-value-BMW", nil)

	defaultCriterion, _ := data.NewStringCriterion("status", data.CriterionOpEq, "active")
	defaultFilter := data.NewFilter()
	defaultFilter.Criteria = []data.Criterion{defaultCriterion}
	defaultFilters := map[string]*data.Filter{
		"default": defaultFilter,
	}

	filters, err := FiltersFromRequestWithDefaults(req, defaultFilters, nil)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.Equal(t, 1, filters.Count())

	// Should use params, not defaults
	items := filters.GetItems()
	assert.Len(t, items, 1)
	assert.Equal(t, "000000000", items[0].Name)
	assert.Len(t, items[0].Filter.Criteria, 1)
	assert.Equal(t, "make", items[0].Filter.Criteria[0].GetKey())
}

func TestFiltersFromGinContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test?filters[]=and-make-eq-value-BMW", nil)

	filters, err := FiltersFromGinContext(c)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.Equal(t, 1, filters.Count())
}

func TestFiltersFromGinContextWithDefaults(t *testing.T) {
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	defaultCriterion, _ := data.NewStringCriterion("status", data.CriterionOpEq, "active")
	defaultFilter := data.NewFilter()
	defaultFilter.Criteria = []data.Criterion{defaultCriterion}
	defaultFilters := map[string]*data.Filter{
		"default": defaultFilter,
	}

	filters, err := FiltersFromGinContextWithDefaults(c, defaultFilters, nil)

	assert.NoError(t, err)
	assert.NotNil(t, filters)
	assert.Equal(t, 1, filters.Count())
}

func TestDirectiveToDataCriterion_Valid(t *testing.T) {
	tests := []struct {
		name             string
		directive        string
		expectedLogic    string
		expectedKey      string
		expectedOperator string
		expectedType     string
		expectedValue    string
	}{
		{
			name:             "basic AND eq",
			directive:        "and-make-eq-value-BMW",
			expectedLogic:    "AND",
			expectedKey:      "make",
			expectedOperator: "eq",
			expectedType:     "value",
			expectedValue:    "BMW",
		},
		{
			name:             "OR with ge",
			directive:        "or-year-ge-value-2020",
			expectedLogic:    "OR",
			expectedKey:      "year",
			expectedOperator: "ge",
			expectedType:     "value",
			expectedValue:    "2020",
		},
		{
			name:             "field type comparison",
			directive:        "and-startDate-lt-field-endDate",
			expectedLogic:    "AND",
			expectedKey:      "startdate",
			expectedOperator: "lt",
			expectedType:     "field",
			expectedValue:    "endDate",
		},
		{
			name:             "value with hyphens",
			directive:        "and-name-eq-value-John-Smith",
			expectedLogic:    "AND",
			expectedKey:      "name",
			expectedOperator: "eq",
			expectedType:     "value",
			expectedValue:    "John-Smith",
		},
		{
			name:             "case insensitive logic",
			directive:        "AND-make-eq-value-BMW",
			expectedLogic:    "AND",
			expectedKey:      "make",
			expectedOperator: "eq",
			expectedType:     "value",
			expectedValue:    "BMW",
		},
		{
			name:             "colon separator",
			directive:        "and:make:eq:value:BMW",
			expectedLogic:    "AND",
			expectedKey:      "make",
			expectedOperator: "eq",
			expectedType:     "value",
			expectedValue:    "BMW",
		},
		{
			name:             "colon separator with colons in value",
			directive:        "and:url:eq:value:https://example.com",
			expectedLogic:    "AND",
			expectedKey:      "url",
			expectedOperator: "eq",
			expectedType:     "value",
			expectedValue:    "https://example.com",
		},
		{
			name:             "hyphen separator with hyphens in value",
			directive:        "and-name-eq-value-John-Smith-Jr",
			expectedLogic:    "AND",
			expectedKey:      "name",
			expectedOperator: "eq",
			expectedType:     "value",
			expectedValue:    "John-Smith-Jr",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			criterion, err := DirectiveToDataCriterion(tt.directive)

			assert.NoError(t, err)
			assert.NotNil(t, criterion)
			assert.Equal(t, tt.expectedLogic, criterion.GetLogic())
			assert.Equal(t, tt.expectedKey, criterion.GetKey())
			assert.Equal(t, tt.expectedOperator, criterion.GetOperator())
			assert.Equal(t, tt.expectedType, criterion.GetType())
			assert.Equal(t, tt.expectedValue, criterion.GetValue())
		})
	}
}

func TestDirectiveToDataCriterion_Invalid(t *testing.T) {
	tests := []struct {
		name          string
		directive     string
		expectedError string
	}{
		{
			name:          "empty directive",
			directive:     "",
			expectedError: "directive cannot be empty",
		},
		{
			name:          "missing parts",
			directive:     "and-make-eq",
			expectedError: "invalid directive format",
		},
		{
			name:          "invalid logic",
			directive:     "bad-make-eq-value-BMW",
			expectedError: "part 1 (logic) must be one of",
		},
		{
			name:          "empty key",
			directive:     "and--eq-value-BMW",
			expectedError: "part 2 (key) cannot be empty",
		},
		{
			name:          "invalid operator",
			directive:     "and-make-invalid-value-BMW",
			expectedError: "part 3 (operator) must be one of",
		},
		{
			name:          "invalid type",
			directive:     "and-make-eq-badtype-BMW",
			expectedError: "part 4 (type) must be one of",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			criterion, err := DirectiveToDataCriterion(tt.directive)

			assert.Error(t, err)
			assert.Nil(t, criterion)
			assert.Contains(t, err.Error(), tt.expectedError)
		})
	}
}

func TestFilters_GetFilter(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[cars][]=and-make-eq-value-BMW&filters[dealers][]=or-city-eq-value-Boston", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)

	// Get existing filter
	carsFilter := filters.GetFilter("cars")
	assert.NotNil(t, carsFilter)
	assert.Len(t, carsFilter.Criteria, 1)
	assert.Equal(t, "make", carsFilter.Criteria[0].GetKey())

	// Get non-existent filter
	nonExistent := filters.GetFilter("nonexistent")
	assert.Nil(t, nonExistent)
}

func TestFilters_GetFilters(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?filters[cars][]=and-make-eq-value-BMW&filters[dealers][]=or-city-eq-value-Boston", nil)

	filters, err := FiltersFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, filters)

	// Test GetFilters() - returns slice
	filterSlice := filters.GetFilters()
	assert.Len(t, filterSlice, 2)
	assert.NotNil(t, filterSlice[0])
	assert.NotNil(t, filterSlice[1])

	// Test GetFiltersMap() - returns map
	filterMap := filters.GetFiltersMap()
	assert.Len(t, filterMap, 2)
	assert.Contains(t, filterMap, "cars")
	assert.Contains(t, filterMap, "dealers")
	assert.NotNil(t, filterMap["cars"])
	assert.NotNil(t, filterMap["dealers"])
}
