package request

import (
	"net/http/httptest"
	"testing"

	"github.com/endor42/common-go/data"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestDisplaysFromRequest_NoDisplayParameters(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, displays)
	assert.True(t, displays.IsEmpty())
	assert.Equal(t, 0, displays.Count())
	assert.Empty(t, displays.GetDisplays())
}

func TestDisplaysFromRequest_SingleDisplayWithoutAlias(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?display[]=name", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, displays)
	assert.Equal(t, 1, displays.Count())
	assert.Equal(t, "name", displays.GetDisplays()[0].Field)
	assert.Equal(t, "", displays.GetDisplays()[0].Alias)
}

func TestDisplaysFromRequest_SingleDisplayWithAlias(t *testing.T) {
	tests := []struct {
		name      string
		url       string
		wantField string
		wantAlias string
	}{
		{
			name:      "colon separator",
			url:       "/test?display[]=date_of_birth:dob",
			wantField: "date_of_birth",
			wantAlias: "dob",
		},
		{
			name:      "hyphen separator",
			url:       "/test?display[]=date_of_birth-dob",
			wantField: "date_of_birth",
			wantAlias: "dob",
		},
		{
			name:      "empty alias with colon",
			url:       "/test?display[]=name:",
			wantField: "name",
			wantAlias: "",
		},
		{
			name:      "empty alias with hyphen",
			url:       "/test?display[]=name-",
			wantField: "name",
			wantAlias: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.url, nil)

			displays, err := DisplaysFromRequest(req)

			assert.NoError(t, err)
			assert.NotNil(t, displays)
			assert.Equal(t, 1, displays.Count())
			assert.Equal(t, tt.wantField, displays.GetDisplays()[0].Field)
			assert.Equal(t, tt.wantAlias, displays.GetDisplays()[0].Alias)
		})
	}
}

func TestDisplaysFromRequest_MultipleDisplays(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?display[]=name&display[]=email&display[]=date_of_birth:dob", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, displays)
	assert.Equal(t, 3, displays.Count())

	// Check all displays
	displayList := displays.GetDisplays()
	assert.Equal(t, "name", displayList[0].Field)
	assert.Equal(t, "", displayList[0].Alias)

	assert.Equal(t, "email", displayList[1].Field)
	assert.Equal(t, "", displayList[1].Alias)

	assert.Equal(t, "date_of_birth", displayList[2].Field)
	assert.Equal(t, "dob", displayList[2].Alias)
}

func TestDisplaysFromRequest_MixedSeparators(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?display[]=name:full_name&display[]=email-mail", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, displays)
	assert.Equal(t, 2, displays.Count())

	displayList := displays.GetDisplays()
	assert.Equal(t, "name", displayList[0].Field)
	assert.Equal(t, "full_name", displayList[0].Alias)

	assert.Equal(t, "email", displayList[1].Field)
	assert.Equal(t, "mail", displayList[1].Alias)
}

func TestDisplaysFromRequest_FieldWithUnderscores(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?display[]=date_of_birth:dob&display[]=first_name", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, displays)
	assert.Equal(t, 2, displays.Count())

	displayList := displays.GetDisplays()
	assert.Equal(t, "date_of_birth", displayList[0].Field)
	assert.Equal(t, "dob", displayList[0].Alias)

	assert.Equal(t, "first_name", displayList[1].Field)
	assert.Equal(t, "", displayList[1].Alias)
}

func TestDisplaysFromRequest_EmptyDirective(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?display[]=", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NotNil(t, displays)
	assert.True(t, displays.IsEmpty())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid display parameters")
	assert.Contains(t, err.Error(), "display[000000000]")
	assert.Contains(t, err.Error(), "directive cannot be empty")
}

func TestDisplaysFromRequest_EmptyField(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?display[]=:alias", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NotNil(t, displays)
	assert.True(t, displays.IsEmpty())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid display parameters")
	assert.Contains(t, err.Error(), "display[000000000]")
	assert.Contains(t, err.Error(), "field cannot be empty")
}

func TestDisplaysFromRequest_PartialInvalid(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?display[]=name&display[]=&display[]=email", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NotNil(t, displays)
	assert.Equal(t, 2, displays.Count(), "should include valid displays")
	assert.Error(t, err, "should return error for invalid display")
	assert.Contains(t, err.Error(), "invalid display parameters")
	assert.Contains(t, err.Error(), "display[000000001]")
	assert.Contains(t, err.Error(), "directive cannot be empty")

	// Valid displays should be included
	displayList := displays.GetDisplays()
	assert.Equal(t, "name", displayList[0].Field)
	assert.Equal(t, "email", displayList[1].Field)
}

func TestDisplaysFromRequest_MultipleInvalid(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?display[]=&display[]=:alias&display[]=", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NotNil(t, displays)
	assert.True(t, displays.IsEmpty(), "all invalid should return empty")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid display parameters")
	assert.Contains(t, err.Error(), "display[000000000]")
	assert.Contains(t, err.Error(), "display[000000001]")
	assert.Contains(t, err.Error(), "display[000000002]")
}

func TestDisplaysFromRequest_NamedParameters(t *testing.T) {
	// Named parameters should be ordered alphabetically by name
	req := httptest.NewRequest("GET", "/test?display[3]=name&display[1]=email&display[2]=date_of_birth:dob", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, displays)
	assert.Equal(t, 3, displays.Count())

	// Should be ordered alphabetically: 1, 2, 3
	items := displays.GetItems()
	assert.Equal(t, "1", items[0].Name)
	assert.Equal(t, "email", items[0].Display.Field)
	assert.Equal(t, "", items[0].Display.Alias)

	assert.Equal(t, "2", items[1].Name)
	assert.Equal(t, "date_of_birth", items[1].Display.Field)
	assert.Equal(t, "dob", items[1].Display.Alias)

	assert.Equal(t, "3", items[2].Name)
	assert.Equal(t, "name", items[2].Display.Field)
	assert.Equal(t, "", items[2].Display.Alias)
}

func TestDisplaysFromRequest_MixedNamedAndUnnamed(t *testing.T) {
	// Mix of named and unnamed parameters
	// Unnamed should get numeric indices (000000000, 000000001)
	// Named should keep their names
	// All should be sorted alphabetically
	req := httptest.NewRequest("GET", "/test?display[]=name&display[xyz]=email&display[]=date_of_birth:dob", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NoError(t, err)
	assert.NotNil(t, displays)
	assert.Equal(t, 3, displays.Count())

	// Should be ordered: 000000000, 000000001, xyz
	items := displays.GetItems()
	assert.Equal(t, "000000000", items[0].Name)
	assert.Equal(t, "name", items[0].Display.Field)
	assert.Equal(t, "", items[0].Display.Alias)

	assert.Equal(t, "000000001", items[1].Name)
	assert.Equal(t, "date_of_birth", items[1].Display.Field)
	assert.Equal(t, "dob", items[1].Display.Alias)

	assert.Equal(t, "xyz", items[2].Name)
	assert.Equal(t, "email", items[2].Display.Field)
	assert.Equal(t, "", items[2].Display.Alias)
}

func TestDisplaysFromRequest_NamedParameterInvalid(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?display[abc]=name&display[def]=&display[xyz]=email", nil)

	displays, err := DisplaysFromRequest(req)

	assert.NotNil(t, displays)
	assert.Equal(t, 2, displays.Count(), "should include valid displays")
	assert.Error(t, err, "should return error for invalid display")
	assert.Contains(t, err.Error(), "invalid display parameters")
	assert.Contains(t, err.Error(), "display[def]")
	assert.Contains(t, err.Error(), "directive cannot be empty")

	// Valid displays should be included (abc and xyz)
	items := displays.GetItems()
	assert.Equal(t, "abc", items[0].Name)
	assert.Equal(t, "name", items[0].Display.Field)

	assert.Equal(t, "xyz", items[1].Name)
	assert.Equal(t, "email", items[1].Display.Field)
}

func TestDisplaysFromRequestWithDefaults_NoParams(t *testing.T) {
	req := httptest.NewRequest("GET", "/test", nil)

	defaultDisplays := []*data.Display{
		data.NewDisplay("id"),
		data.NewDisplay("name"),
	}

	displays, err := DisplaysFromRequestWithDefaults(req, defaultDisplays, nil)

	assert.NoError(t, err)
	assert.NotNil(t, displays)
	assert.Equal(t, 2, displays.Count())
	assert.Equal(t, "id", displays.GetDisplays()[0].Field)
	assert.Equal(t, "name", displays.GetDisplays()[1].Field)
}

func TestDisplaysFromRequestWithDefaults_WithParams(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?display[]=email", nil)

	defaultDisplays := []*data.Display{
		data.NewDisplay("id"),
		data.NewDisplay("name"),
	}

	displays, err := DisplaysFromRequestWithDefaults(req, defaultDisplays, nil)

	assert.NoError(t, err)
	assert.NotNil(t, displays)
	assert.Equal(t, 1, displays.Count(), "should use params, not defaults")
	assert.Equal(t, "email", displays.GetDisplays()[0].Field)
}

func TestDisplaysFromRequestWithDefaults_AllInvalidUsesDefaults(t *testing.T) {
	req := httptest.NewRequest("GET", "/test?display[]=&display[]=:alias", nil)

	defaultDisplays := []*data.Display{
		data.NewDisplay("id"),
		data.NewDisplay("name"),
	}

	displays, err := DisplaysFromRequestWithDefaults(req, defaultDisplays, nil)

	assert.Error(t, err, "should return error for invalid displays")
	assert.NotNil(t, displays)
	assert.Equal(t, 2, displays.Count(), "should use defaults when all invalid")
	assert.Equal(t, "id", displays.GetDisplays()[0].Field)
	assert.Equal(t, "name", displays.GetDisplays()[1].Field)
}

func TestDisplaysFromGinContext_GinIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		url            string
		wantCount      int
		wantError      bool
		wantFirstField string
	}{
		{
			name:      "no displays",
			url:       "/test",
			wantCount: 0,
			wantError: false,
		},
		{
			name:           "valid display",
			url:            "/test?display[]=name",
			wantCount:      1,
			wantError:      false,
			wantFirstField: "name",
		},
		{
			name:           "multiple valid displays",
			url:            "/test?display[]=name&display[]=email:mail",
			wantCount:      2,
			wantError:      false,
			wantFirstField: "name",
		},
		{
			name:      "invalid display",
			url:       "/test?display[]=",
			wantCount: 0,
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(w)
			c.Request = httptest.NewRequest("GET", tt.url, nil)

			displays, err := DisplaysFromGinContext(c)

			assert.NotNil(t, displays)
			assert.Equal(t, tt.wantCount, displays.Count())
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				if tt.wantCount > 0 {
					assert.Equal(t, tt.wantFirstField, displays.GetDisplays()[0].Field)
				}
			}
		})
	}
}

func TestDisplaysFromGinContextWithDefaults_GinIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	defaultDisplays := []*data.Display{
		data.NewDisplay("id"),
		data.NewDisplay("name"),
	}

	displays, err := DisplaysFromGinContextWithDefaults(c, defaultDisplays, nil)

	assert.NoError(t, err)
	assert.NotNil(t, displays)
	assert.Equal(t, 2, displays.Count())
	assert.Equal(t, "id", displays.GetDisplays()[0].Field)
	assert.Equal(t, "name", displays.GetDisplays()[1].Field)
}

func TestDirectiveToDataDisplay_ValidDirectives(t *testing.T) {
	tests := []struct {
		name      string
		directive string
		wantField string
		wantAlias string
	}{
		{
			name:      "field only",
			directive: "name",
			wantField: "name",
			wantAlias: "",
		},
		{
			name:      "field with colon separator",
			directive: "date_of_birth:dob",
			wantField: "date_of_birth",
			wantAlias: "dob",
		},
		{
			name:      "field with hyphen separator",
			directive: "date_of_birth-dob",
			wantField: "date_of_birth",
			wantAlias: "dob",
		},
		{
			name:      "field with empty alias colon",
			directive: "name:",
			wantField: "name",
			wantAlias: "",
		},
		{
			name:      "field with empty alias hyphen",
			directive: "name-",
			wantField: "name",
			wantAlias: "",
		},
		{
			name:      "field with underscores",
			directive: "first_name",
			wantField: "first_name",
			wantAlias: "",
		},
		{
			name:      "field with underscores and alias",
			directive: "first_name:fname",
			wantField: "first_name",
			wantAlias: "fname",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			display, err := DirectiveToDataDisplay(tt.directive)

			assert.NoError(t, err)
			assert.NotNil(t, display)
			assert.Equal(t, tt.wantField, display.Field)
			assert.Equal(t, tt.wantAlias, display.Alias)
		})
	}
}

func TestDirectiveToDataDisplay_InvalidDirectives(t *testing.T) {
	tests := []struct {
		name         string
		directive    string
		wantErrorMsg string
	}{
		{
			name:         "empty directive",
			directive:    "",
			wantErrorMsg: "directive cannot be empty",
		},
		{
			name:         "empty field with colon",
			directive:    ":alias",
			wantErrorMsg: "field cannot be empty",
		},
		{
			name:         "empty field with hyphen",
			directive:    "-alias",
			wantErrorMsg: "field cannot be empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			display, err := DirectiveToDataDisplay(tt.directive)

			assert.Error(t, err)
			assert.Nil(t, display)
			assert.Contains(t, err.Error(), tt.wantErrorMsg)
		})
	}
}
