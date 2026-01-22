package request

import (
	"net/http/httptest"
	"testing"

	"github.com/endor42/common-go/data"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSortsFromRequest_NoSortParameters(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)

	sorts, err := SortsFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, sorts)
	assert.True(t, sorts.IsEmpty())
	assert.Equal(t, 0, sorts.Count())
	assert.Empty(t, sorts.GetSorts())
}

func TestSortsFromRequest_SingleSortWithDirection(t *testing.T) {
	tests := []struct {
		name              string
		url               string
		expectedField     string
		expectedDirection string
	}{
		{
			name:              "hyphen separator desc",
			url:               "/test?sort[]=name-desc",
			expectedField:     "name",
			expectedDirection: "DESC",
		},
		{
			name:              "hyphen separator asc",
			url:               "/test?sort[]=price-asc",
			expectedField:     "price",
			expectedDirection: "ASC",
		},
		{
			name:              "colon separator desc",
			url:               "/test?sort[]=name:desc",
			expectedField:     "name",
			expectedDirection: "DESC",
		},
		{
			name:              "colon separator asc",
			url:               "/test?sort[]=price:asc",
			expectedField:     "price",
			expectedDirection: "ASC",
		},
		{
			name:              "case insensitive DESC",
			url:               "/test?sort[]=name-DESC",
			expectedField:     "name",
			expectedDirection: "DESC",
		},
		{
			name:              "case insensitive desc",
			url:               "/test?sort[]=name-desc",
			expectedField:     "name",
			expectedDirection: "DESC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.url, nil)

			sorts, err := SortsFromRequest(req)

			assert.NoError(t, err)
			assert.NotNil(t, sorts)
			assert.False(t, sorts.IsEmpty())
			assert.Equal(t, 1, sorts.Count())
			assert.Len(t, sorts.GetSorts(), 1)
			assert.Equal(t, tt.expectedField, sorts.GetSorts()[0].Field)
			assert.Equal(t, tt.expectedDirection, sorts.GetSorts()[0].Direction)
		})
	}
}

func TestSortsFromRequest_SingleSortWithoutDirection(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?sort[]=name", nil)

	sorts, err := SortsFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, sorts)
	assert.Equal(t, 1, sorts.Count())
	assert.Equal(t, "name", sorts.GetSorts()[0].Field)
	assert.Equal(t, "ASC", sorts.GetSorts()[0].Direction, "should default to ASC")
}

func TestSortsFromRequest_MultipleSorts(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?sort[]=name-desc&sort[]=price-asc&sort[]=createdAt", nil)

	sorts, err := SortsFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, sorts)
	assert.Equal(t, 3, sorts.Count())

	// First sort: name DESC
	assert.Equal(t, "name", sorts.GetSorts()[0].Field)
	assert.Equal(t, "DESC", sorts.GetSorts()[0].Direction)

	// Second sort: price ASC
	assert.Equal(t, "price", sorts.GetSorts()[1].Field)
	assert.Equal(t, "ASC", sorts.GetSorts()[1].Direction)

	// Third sort: createdAt ASC (default)
	assert.Equal(t, "createdAt", sorts.GetSorts()[2].Field)
	assert.Equal(t, "ASC", sorts.GetSorts()[2].Direction)
}

func TestSortsFromRequest_MixedSeparators(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?sort[]=name:desc&sort[]=price-asc", nil)

	sorts, err := SortsFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, sorts)
	assert.Equal(t, 2, sorts.Count())
	assert.Equal(t, "name", sorts.GetSorts()[0].Field)
	assert.Equal(t, "DESC", sorts.GetSorts()[0].Direction)
	assert.Equal(t, "price", sorts.GetSorts()[1].Field)
	assert.Equal(t, "ASC", sorts.GetSorts()[1].Direction)
}

func TestSortsFromRequest_FieldWithHyphens(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?sort[]=created-at-desc", nil)

	sorts, err := SortsFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, sorts)
	assert.Equal(t, 1, sorts.Count())
	assert.Equal(t, "created-at", sorts.GetSorts()[0].Field)
	assert.Equal(t, "DESC", sorts.GetSorts()[0].Direction)
}

func TestSortsFromRequest_InvalidDirection(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?sort[]=name-invalid", nil)

	sorts, err := SortsFromRequest(req)

	assert.NotNil(t, sorts)
	assert.True(t, sorts.IsEmpty(), "should return empty on all invalid")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid sort parameters")
	assert.Contains(t, err.Error(), "sort[000000000]")
	assert.Contains(t, err.Error(), "name-invalid")
	assert.Contains(t, err.Error(), "invalid sort direction")
}

func TestSortsFromRequest_EmptyDirective(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?sort[]=", nil)

	sorts, err := SortsFromRequest(req)

	assert.NotNil(t, sorts)
	assert.True(t, sorts.IsEmpty())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid sort parameters")
	assert.Contains(t, err.Error(), "sort[000000000]")
	assert.Contains(t, err.Error(), "directive cannot be empty")
}

func TestSortsFromRequest_PartialInvalid(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?sort[]=name-desc&sort[]=invalid-bad&sort[]=price-asc", nil)

	sorts, err := SortsFromRequest(req)

	assert.NotNil(t, sorts)
	assert.Equal(t, 2, sorts.Count(), "should include valid sorts")
	assert.Error(t, err, "should return error for invalid sort")
	assert.Contains(t, err.Error(), "invalid sort parameters")
	assert.Contains(t, err.Error(), "sort[000000001]")
	assert.Contains(t, err.Error(), "invalid-bad")

	// Valid sorts should be included
	assert.Equal(t, "name", sorts.GetSorts()[0].Field)
	assert.Equal(t, "DESC", sorts.GetSorts()[0].Direction)
	assert.Equal(t, "price", sorts.GetSorts()[1].Field)
	assert.Equal(t, "ASC", sorts.GetSorts()[1].Direction)
}

func TestSortsFromRequest_MultipleInvalid(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?sort[]=&sort[]=name-invalid&sort[]=price-bad", nil)

	sorts, err := SortsFromRequest(req)

	assert.NotNil(t, sorts)
	assert.True(t, sorts.IsEmpty(), "all invalid should return empty")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid sort parameters")
	assert.Contains(t, err.Error(), "sort[000000000]")
	assert.Contains(t, err.Error(), "sort[000000001]")
	assert.Contains(t, err.Error(), "sort[000000002]")
}

func TestSortsFromRequest_NamedParameters(t *testing.T) {
	// Named parameters should be ordered alphabetically by name
	req := httptest.NewRequest("GET", "/test?sort[def]=name-desc&sort[abc]=price-asc&sort[xyz]=created_at", nil)

	sorts, err := SortsFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, sorts)
	assert.Equal(t, 3, sorts.Count())

	// Should be ordered alphabetically: abc, def, xyz
	items := sorts.GetItems()
	assert.Equal(t, "abc", items[0].Name)
	assert.Equal(t, "price", items[0].Sort.Field)
	assert.Equal(t, "ASC", items[0].Sort.Direction)

	assert.Equal(t, "def", items[1].Name)
	assert.Equal(t, "name", items[1].Sort.Field)
	assert.Equal(t, "DESC", items[1].Sort.Direction)

	assert.Equal(t, "xyz", items[2].Name)
	assert.Equal(t, "created_at", items[2].Sort.Field)
	assert.Equal(t, "ASC", items[2].Sort.Direction)
}

func TestSortsFromRequest_MixedNamedAndUnnamed(t *testing.T) {
	// Mix of named and unnamed parameters
	// Unnamed should get numeric indices (000000000, 000000001)
	// Named should keep their names
	// All should be sorted alphabetically
	req := httptest.NewRequest("GET", "/test?sort[]=name-desc&sort[xyz]=price-asc&sort[]=created_at", nil)

	sorts, err := SortsFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, sorts)
	assert.Equal(t, 3, sorts.Count())

	// Should be ordered: 000000000, 000000001, xyz
	items := sorts.GetItems()
	assert.Equal(t, "000000000", items[0].Name)
	assert.Equal(t, "name", items[0].Sort.Field)
	assert.Equal(t, "DESC", items[0].Sort.Direction)

	assert.Equal(t, "000000001", items[1].Name)
	assert.Equal(t, "created_at", items[1].Sort.Field)
	assert.Equal(t, "ASC", items[1].Sort.Direction)

	assert.Equal(t, "xyz", items[2].Name)
	assert.Equal(t, "price", items[2].Sort.Field)
	assert.Equal(t, "ASC", items[2].Sort.Direction)
}

func TestSortsFromRequest_NamedParameterInvalid(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?sort[abc]=name-desc&sort[def]=invalid-bad&sort[xyz]=price-asc", nil)

	sorts, err := SortsFromRequest(req)

	assert.NotNil(t, sorts)
	assert.Equal(t, 2, sorts.Count(), "should include valid sorts")
	assert.Error(t, err, "should return error for invalid sort")
	assert.Contains(t, err.Error(), "invalid sort parameters")
	assert.Contains(t, err.Error(), "sort[def]")
	assert.Contains(t, err.Error(), "invalid-bad")

	// Valid sorts should be included (abc and xyz)
	items := sorts.GetItems()
	assert.Equal(t, "abc", items[0].Name)
	assert.Equal(t, "name", items[0].Sort.Field)

	assert.Equal(t, "xyz", items[1].Name)
	assert.Equal(t, "price", items[1].Sort.Field)
}

func TestSortsFromRequestWithDefaults_NoParams(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)

	defaultSort, _ := data.NewSortDesc("createdAt")
	defaultSorts := []*data.Sort{defaultSort}

	sorts, err := SortsFromRequestWithDefaults(req, defaultSorts, nil)

	assert.NoError(t, err)
	assert.NotNil(t, sorts)
	assert.Equal(t, 1, sorts.Count())
	assert.Equal(t, "createdAt", sorts.GetSorts()[0].Field)
	assert.Equal(t, "DESC", sorts.GetSorts()[0].Direction)
}

func TestSortsFromRequestWithDefaults_WithParams(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?sort[]=name-asc", nil)

	defaultSort, _ := data.NewSortDesc("createdAt")
	defaultSorts := []*data.Sort{defaultSort}

	sorts, err := SortsFromRequestWithDefaults(req, defaultSorts, nil)

	assert.NoError(t, err)
	assert.NotNil(t, sorts)
	assert.Equal(t, 1, sorts.Count())
	// Should use provided sort, not default
	assert.Equal(t, "name", sorts.GetSorts()[0].Field)
	assert.Equal(t, "ASC", sorts.GetSorts()[0].Direction)
}

func TestSortsFromRequestWithDefaults_AllInvalidUsesDefaults(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?sort[]=name-invalid", nil)

	defaultSort, _ := data.NewSortDesc("createdAt")
	defaultSorts := []*data.Sort{defaultSort}

	sorts, err := SortsFromRequestWithDefaults(req, defaultSorts, nil)

	assert.Error(t, err)
	assert.NotNil(t, sorts)
	assert.Equal(t, 1, sorts.Count(), "should use defaults when all invalid")
	assert.Equal(t, "createdAt", sorts.GetSorts()[0].Field)
	assert.Equal(t, "DESC", sorts.GetSorts()[0].Direction)
}

func TestSortsFromGinContext_GinIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name        string
		url         string
		expectCount int
		expectError bool
	}{
		{
			name:        "no sorts",
			url:         "/test",
			expectCount: 0,
			expectError: false,
		},
		{
			name:        "valid sort",
			url:         "/test?sort[]=name-desc",
			expectCount: 1,
			expectError: false,
		},
		{
			name:        "multiple valid sorts",
			url:         "/test?sort[]=name-desc&sort[]=price-asc",
			expectCount: 2,
			expectError: false,
		},
		{
			name:        "invalid sort",
			url:         "/test?sort[]=name-invalid",
			expectCount: 0,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", tt.url, nil)

			sorts, err := SortsFromGinContext(c)

			assert.NotNil(t, sorts)
			assert.Equal(t, tt.expectCount, sorts.Count())

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSortsFromGinContextWithDefaults_GinIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test?sort[]=name-asc", nil)

	defaultSort, _ := data.NewSortDesc("createdAt")
	defaultSorts := []*data.Sort{defaultSort}

	sorts, err := SortsFromGinContextWithDefaults(c, defaultSorts, nil)

	assert.NoError(t, err)
	assert.NotNil(t, sorts)
	assert.Equal(t, 1, sorts.Count())
	assert.Equal(t, "name", sorts.GetSorts()[0].Field)
	assert.Equal(t, "ASC", sorts.GetSorts()[0].Direction)
}

func TestDirectiveToDataSort_ValidDirectives(t *testing.T) {
	tests := []struct {
		name              string
		directive         string
		expectedField     string
		expectedDirection string
	}{
		{
			name:              "hyphen separator desc",
			directive:         "name-desc",
			expectedField:     "name",
			expectedDirection: "DESC",
		},
		{
			name:              "hyphen separator asc",
			directive:         "price-asc",
			expectedField:     "price",
			expectedDirection: "ASC",
		},
		{
			name:              "colon separator desc",
			directive:         "name:desc",
			expectedField:     "name",
			expectedDirection: "DESC",
		},
		{
			name:              "colon separator asc",
			directive:         "price:asc",
			expectedField:     "price",
			expectedDirection: "ASC",
		},
		{
			name:              "no direction defaults to asc",
			directive:         "name",
			expectedField:     "name",
			expectedDirection: "ASC",
		},
		{
			name:              "field with hyphens",
			directive:         "created-at-desc",
			expectedField:     "created-at",
			expectedDirection: "DESC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sort, err := DirectiveToDataSort(tt.directive)

			assert.NoError(t, err)
			assert.NotNil(t, sort)
			assert.Equal(t, tt.expectedField, sort.Field)
			assert.Equal(t, tt.expectedDirection, sort.Direction)
		})
	}
}

func TestDirectiveToDataSort_InvalidDirectives(t *testing.T) {
	tests := []struct {
		name      string
		directive string
		errorMsg  string
	}{
		{
			name:      "empty directive",
			directive: "",
			errorMsg:  "directive cannot be empty",
		},
		{
			name:      "invalid direction",
			directive: "name-invalid",
			errorMsg:  "invalid sort direction",
		},
		{
			name:      "invalid direction with colon",
			directive: "name:bad",
			errorMsg:  "invalid sort direction",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sort, err := DirectiveToDataSort(tt.directive)

			assert.Nil(t, sort)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.errorMsg)
		})
	}
}
