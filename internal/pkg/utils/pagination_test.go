package utils

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewListQueryFromQueryParams(t *testing.T) {
	tests := []struct {
		name          string
		sizeStr       string
		pageStr       string
		expectedSize  int
		expectedPage  int
	}{
		{
			name:         "normal values",
			sizeStr:      "20",
			pageStr:      "3",
			expectedSize: 20,
			expectedPage: 3,
		},
		{
			name:         "default values when empty",
			sizeStr:      "",
			pageStr:      "",
			expectedSize: defaultSize,
			expectedPage: defaultPage,
		},
		{
			name:         "invalid size uses default",
			sizeStr:      "abc",
			pageStr:      "2",
			expectedSize: defaultSize,
			expectedPage: 2,
		},
		{
			name:         "invalid page uses default",
			sizeStr:      "15",
			pageStr:      "xyz",
			expectedSize: 15,
			expectedPage: defaultPage,
		},
		{
			name:         "negative size normalized to default",
			sizeStr:      "-10",
			pageStr:      "2",
			expectedSize: defaultSize,
			expectedPage: 2,
		},
		{
			name:         "zero size normalized to default",
			sizeStr:      "0",
			pageStr:      "2",
			expectedSize: defaultSize,
			expectedPage: 2,
		},
		{
			name:         "negative page normalized to default",
			sizeStr:      "10",
			pageStr:      "-5",
			expectedSize: 10,
			expectedPage: defaultPage,
		},
		{
			name:         "zero page normalized to default",
			sizeStr:      "10",
			pageStr:      "0",
			expectedSize: 10,
			expectedPage: defaultPage,
		},
		{
			name:         "size exceeds maxSize clamped to maxSize",
			sizeStr:      "200",
			pageStr:      "1",
			expectedSize: maxSize,
			expectedPage: 1,
		},
		{
			name:         "large valid size within max",
			sizeStr:      "50",
			pageStr:      "10",
			expectedSize: 50,
			expectedPage: 10,
		},
		{
			name:         "exactly maxSize",
			sizeStr:      "100",
			pageStr:      "1",
			expectedSize: 100,
			expectedPage: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := NewListQueryFromQueryParams(tt.sizeStr, tt.pageStr)

			assert.Equal(t, tt.expectedSize, q.GetSize(), "GetSize() mismatch")
			assert.Equal(t, tt.expectedPage, q.GetPage(), "GetPage() mismatch")
		})
	}
}

func TestNewListQuery(t *testing.T) {
	tests := []struct {
		name          string
		size          int
		page          int
		expectedSize  int
		expectedPage  int
	}{
		{
			name:         "normal values",
			size:         15,
			page:         2,
			expectedSize: 15,
			expectedPage: 2,
		},
		{
			name:         "negative size normalized",
			size:         -5,
			page:         1,
			expectedSize: defaultSize,
			expectedPage: 1,
		},
		{
			name:         "zero size normalized",
			size:         0,
			page:         1,
			expectedSize: defaultSize,
			expectedPage: 1,
		},
		{
			name:         "negative page normalized",
			size:         10,
			page:         -1,
			expectedSize: 10,
			expectedPage: defaultPage,
		},
		{
			name:         "zero page normalized",
			size:         10,
			page:         0,
			expectedSize: 10,
			expectedPage: defaultPage,
		},
		{
			name:         "size exceeds maxSize clamped",
			size:         150,
			page:         1,
			expectedSize: maxSize,
			expectedPage: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := NewListQuery(tt.size, tt.page)

			assert.Equal(t, tt.expectedSize, q.GetSize(), "GetSize() mismatch")
			assert.Equal(t, tt.expectedPage, q.GetPage(), "GetPage() mismatch")
		})
	}
}

func TestListQuery_GetOffset(t *testing.T) {
	tests := []struct {
		name           string
		size           int
		page           int
		expectedOffset int
	}{
		{
			name:           "page 1 offset 0",
			size:           10,
			page:           1,
			expectedOffset: 0,
		},
		{
			name:           "page 2 offset 10",
			size:           10,
			page:           2,
			expectedOffset: 10,
		},
		{
			name:           "page 3 offset 40 with size 20",
			size:           20,
			page:           3,
			expectedOffset: 40,
		},
		{
			name:           "zero page normalized to page 1",
			size:           10,
			page:           0,
			expectedOffset: 0,
		},
		{
			name:           "negative page normalized to page 1",
			size:           10,
			page:           -5,
			expectedOffset: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := NewListQuery(tt.size, tt.page)

			assert.Equal(t, tt.expectedOffset, q.GetOffset(), "GetOffset() mismatch")
		})
	}
}

func TestListQuery_GetLimit(t *testing.T) {
	tests := []struct {
		name          string
		size          int
		expectedLimit int
	}{
		{
			name:          "normal size",
			size:          25,
			expectedLimit: 25,
		},
		{
			name:          "negative size normalized",
			size:          -10,
			expectedLimit: defaultSize,
		},
		{
			name:          "zero size normalized",
			size:          0,
			expectedLimit: defaultSize,
		},
		{
			name:          "size exceeds maxSize clamped",
			size:          200,
			expectedLimit: maxSize,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := NewListQuery(tt.size, 1)

			assert.Equal(t, tt.expectedLimit, q.GetLimit(), "GetLimit() mismatch")
		})
	}
}

func TestListQuery_SetSize(t *testing.T) {
	q := &ListQuery{}

	err := q.SetSize("25")
	require.NoError(t, err)
	assert.Equal(t, 25, q.GetSize())

	err = q.SetSize("")
	require.NoError(t, err)
	assert.Equal(t, defaultSize, q.GetSize())

	err = q.SetSize("-5")
	require.NoError(t, err)
	assert.Equal(t, defaultSize, q.GetSize())

	err = q.SetSize("200")
	require.NoError(t, err)
	assert.Equal(t, maxSize, q.GetSize())

	err = q.SetSize("invalid")
	require.Error(t, err)
}

func TestListQuery_SetPage(t *testing.T) {
	q := &ListQuery{}

	err := q.SetPage("5")
	require.NoError(t, err)
	assert.Equal(t, 5, q.GetPage())

	err = q.SetPage("")
	require.NoError(t, err)
	assert.Equal(t, defaultPage, q.GetPage())

	err = q.SetPage("-10")
	require.NoError(t, err)
	assert.Equal(t, defaultPage, q.GetPage())

	err = q.SetPage("0")
	require.NoError(t, err)
	assert.Equal(t, defaultPage, q.GetPage())

	err = q.SetPage("invalid")
	require.Error(t, err)
}

func TestNewListResult(t *testing.T) {
	items := []string{"item1", "item2", "item3"}

	result := NewListResult(items, 10, 1, 25)

	assert.Equal(t, 3, len(result.Items))
	assert.Equal(t, 10, result.Size)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, int64(25), result.TotalItems)
	assert.Equal(t, 3, result.TotalPage)
}

func TestNewListResult_EmptyItems(t *testing.T) {
	items := []string{}

	result := NewListResult(items, 10, 2, 0)

	assert.Equal(t, 0, len(result.Items))
	assert.Equal(t, 10, result.Size)
	assert.Equal(t, 2, result.Page)
	assert.Equal(t, int64(0), result.TotalItems)
	assert.Equal(t, 0, result.TotalPage)
}

func TestListQuery_DirectFieldAssignment_StillNormalized(t *testing.T) {
	q := &ListQuery{
		Size: -100,
		Page: -50,
	}

	assert.Equal(t, defaultSize, q.GetSize(), "GetSize() should normalize negative size")
	assert.Equal(t, defaultPage, q.GetPage(), "GetPage() should normalize negative page")
	assert.Equal(t, 0, q.GetOffset(), "GetOffset() should be 0 for normalized page 1")

	q.Size = 300
	q.Page = 0

	assert.Equal(t, maxSize, q.GetSize(), "GetSize() should clamp to maxSize")
	assert.Equal(t, defaultPage, q.GetPage(), "GetPage() should normalize zero page")
}

func TestGetListQueryFromCtx(t *testing.T) {
	tests := []struct {
		name          string
		size          string
		page          string
		orderBy       string
		expectedSize  int
		expectedPage  int
		expectedOrder string
		expectError   bool
	}{
		{
			name:          "normal values",
			size:          "20",
			page:          "3",
			orderBy:       "name ASC",
			expectedSize:  20,
			expectedPage:  3,
			expectedOrder: "name ASC",
			expectError:   false,
		},
		{
			name:          "default values when empty",
			size:          "",
			page:          "",
			orderBy:       "",
			expectedSize:  defaultSize,
			expectedPage:  defaultPage,
			expectedOrder: "",
			expectError:   false,
		},
		{
			name:          "invalid size returns error",
			size:          "abc",
			page:          "2",
			orderBy:       "",
			expectedSize:  0,
			expectedPage:  0,
			expectedOrder: "",
			expectError:   true,
		},
		{
			name:          "invalid page returns error",
			size:          "15",
			page:          "xyz",
			orderBy:       "",
			expectedSize:  0,
			expectedPage:  0,
			expectedOrder: "",
			expectError:   true,
		},
		{
			name:          "negative size normalized to default",
			size:          "-10",
			page:          "2",
			orderBy:       "",
			expectedSize:  defaultSize,
			expectedPage:  2,
			expectedOrder: "",
			expectError:   false,
		},
		{
			name:          "zero size normalized to default",
			size:          "0",
			page:          "2",
			orderBy:       "",
			expectedSize:  defaultSize,
			expectedPage:  2,
			expectedOrder: "",
			expectError:   false,
		},
		{
			name:          "negative page normalized to default",
			size:          "10",
			page:          "-5",
			orderBy:       "",
			expectedSize:  10,
			expectedPage:  defaultPage,
			expectedOrder: "",
			expectError:   false,
		},
		{
			name:          "zero page normalized to default",
			size:          "10",
			page:          "0",
			orderBy:       "",
			expectedSize:  10,
			expectedPage:  defaultPage,
			expectedOrder: "",
			expectError:   false,
		},
		{
			name:          "size exceeds maxSize clamped to maxSize",
			size:          "200",
			page:          "1",
			orderBy:       "",
			expectedSize:  maxSize,
			expectedPage:  1,
			expectedOrder: "",
			expectError:   false,
		},
		{
			name:          "exactly maxSize",
			size:          "100",
			page:          "1",
			orderBy:       "",
			expectedSize:  100,
			expectedPage:  1,
			expectedOrder: "",
			expectError:   false,
		},
		{
			name:          "with orderBy desc",
			size:          "10",
			page:          "2",
			orderBy:       "createdAt DESC",
			expectedSize:  10,
			expectedPage:  2,
			expectedOrder: "createdAt DESC",
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/", nil)

			q := req.URL.Query()
			if tt.size != "" {
				q.Add("size", tt.size)
			}
			if tt.page != "" {
				q.Add("page", tt.page)
			}
			if tt.orderBy != "" {
				q.Add("orderBy", tt.orderBy)
			}
			req.URL.RawQuery = q.Encode()

			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)

			result, err := GetListQueryFromCtx(c)

			if tt.expectError {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.expectedSize, result.GetSize(), "GetSize() mismatch")
			assert.Equal(t, tt.expectedPage, result.GetPage(), "GetPage() mismatch")
			assert.Equal(t, tt.expectedOrder, result.GetOrderBy(), "GetOrderBy() mismatch")
		})
	}
}
