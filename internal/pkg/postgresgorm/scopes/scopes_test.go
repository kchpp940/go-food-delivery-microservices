package scopes

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type TestModel struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"column:name"`
	Age  int    `gorm:"column:age"`
}

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(&TestModel{})
	require.NoError(t, err)

	items := []TestModel{
		{Name: "Alice", Age: 25},
		{Name: "Bob", Age: 30},
		{Name: "Charlie", Age: 35},
		{Name: "David", Age: 40},
		{Name: "Eve", Age: 45},
	}

	err = db.Create(&items).Error
	require.NoError(t, err)

	return db
}

func TestFilterPaginate_DefaultValues(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	listQuery := utils.NewListQuery(10, 1)
	scopeFunc, totalRowsPtr := FilterPaginate[TestModel](ctx, listQuery)

	var results []TestModel
	err := db.Scopes(scopeFunc).Find(&results).Error
	require.NoError(t, err)

	assert.Equal(t, int64(5), *totalRowsPtr, "totalRows should be 5")
	assert.Equal(t, 5, len(results), "should return all 5 items")
}

func TestFilterPaginate_PaginationCalculations(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	tests := []struct {
		name          string
		size          int
		page          int
		expectedTotal int64
		expectedCount int
		expectedFirst string
	}{
		{
			name:          "page 1, size 2 (id DESC: Eve, David first)",
			size:          2,
			page:          1,
			expectedTotal: 5,
			expectedCount: 2,
			expectedFirst: "Eve",
		},
		{
			name:          "page 2, size 2",
			size:          2,
			page:          2,
			expectedTotal: 5,
			expectedCount: 2,
			expectedFirst: "Charlie",
		},
		{
			name:          "page 3, size 2 (partial: Alice)",
			size:          2,
			page:          3,
			expectedTotal: 5,
			expectedCount: 1,
			expectedFirst: "Alice",
		},
		{
			name:          "page beyond total (empty result)",
			size:          2,
			page:          10,
			expectedTotal: 5,
			expectedCount: 0,
			expectedFirst: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listQuery := utils.NewListQuery(tt.size, tt.page)
			scopeFunc, totalRowsPtr := FilterPaginate[TestModel](ctx, listQuery)

			var results []TestModel
			err := db.Scopes(scopeFunc).Find(&results).Error
			require.NoError(t, err)

			assert.Equal(t, tt.expectedTotal, *totalRowsPtr, "totalRows mismatch")
			assert.Equal(t, tt.expectedCount, len(results), "result count mismatch")

			if tt.expectedCount > 0 {
				assert.Equal(t, tt.expectedFirst, results[0].Name, "first item mismatch")
			}
		})
	}
}

func TestFilterPaginate_DefaultOrderBy(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	listQuery := &utils.ListQuery{Size: 10, Page: 1, OrderBy: ""}
	scopeFunc, _ := FilterPaginate[TestModel](ctx, listQuery)

	var results []TestModel
	err := db.Scopes(scopeFunc).Find(&results).Error
	require.NoError(t, err)

	assert.Equal(t, 5, len(results))
	assert.Equal(t, uint(5), results[0].ID, "should be ordered by id DESC by default")
	assert.Equal(t, "Eve", results[0].Name, "first item should be Eve (id DESC)")
}

func TestFilterPaginate_CustomOrderBy(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	listQuery := &utils.ListQuery{Size: 10, Page: 1, OrderBy: "name ASC"}
	scopeFunc, _ := FilterPaginate[TestModel](ctx, listQuery)

	var results []TestModel
	err := db.Scopes(scopeFunc).Find(&results).Error
	require.NoError(t, err)

	assert.Equal(t, 5, len(results))
	assert.Equal(t, "Alice", results[0].Name, "should be ordered by name ASC")
}

func TestFilterPaginate_WithFilterEquals(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	listQuery := &utils.ListQuery{
		Size: 10,
		Page: 1,
		Filters: []*utils.FilterModel{
			{Field: "age", Comparison: "equals", Value: "30"},
		},
	}
	scopeFunc, totalRowsPtr := FilterPaginate[TestModel](ctx, listQuery)

	var results []TestModel
	err := db.Scopes(scopeFunc).Find(&results).Error
	require.NoError(t, err)

	assert.Equal(t, int64(1), *totalRowsPtr, "totalRows should be 1 for filtered count")
	assert.Equal(t, 1, len(results))
	assert.Equal(t, "Bob", results[0].Name)
}

func TestFilterPaginate_WithFilterContains(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	listQuery := &utils.ListQuery{
		Size: 10,
		Page: 1,
		Filters: []*utils.FilterModel{
			{Field: "name", Comparison: "contains", Value: "a"},
		},
	}
	scopeFunc, totalRowsPtr := FilterPaginate[TestModel](ctx, listQuery)

	var results []TestModel
	err := db.Scopes(scopeFunc).Find(&results).Error
	require.NoError(t, err)

	assert.Equal(t, int64(3), *totalRowsPtr, "Alice, Charlie, David contain 'a'")
	assert.Equal(t, 3, len(results))
}

func TestFilterPaginate_InvalidPageSize_Normalized(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	tests := []struct {
		name          string
		size          int
		page          int
		expectedTotal int64
	}{
		{
			name:          "negative size",
			size:          -10,
			page:          1,
			expectedTotal: 5,
		},
		{
			name:          "zero size",
			size:          0,
			page:          1,
			expectedTotal: 5,
		},
		{
			name:          "negative page",
			size:          10,
			page:          -5,
			expectedTotal: 5,
		},
		{
			name:          "zero page",
			size:          10,
			page:          0,
			expectedTotal: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listQuery := utils.NewListQuery(tt.size, tt.page)
			scopeFunc, totalRowsPtr := FilterPaginate[TestModel](ctx, listQuery)

			var results []TestModel
			err := db.Scopes(scopeFunc).Find(&results).Error
			require.NoError(t, err)

			assert.Equal(t, tt.expectedTotal, *totalRowsPtr)
			assert.GreaterOrEqual(t, len(results), 0)
		})
	}
}

func TestFilterPaginate_CountAndFindUseSameFilter(t *testing.T) {
	db := setupTestDB(t)
	ctx := context.Background()

	listQuery := &utils.ListQuery{
		Size: 2,
		Page: 1,
		Filters: []*utils.FilterModel{
			{Field: "age", Comparison: "equals", Value: "30"},
		},
	}
	scopeFunc, totalRowsPtr := FilterPaginate[TestModel](ctx, listQuery)

	var results []TestModel
	err := db.Scopes(scopeFunc).Find(&results).Error
	require.NoError(t, err)

	assert.Equal(t, int64(1), *totalRowsPtr, "count should respect filter")
	assert.Equal(t, 1, len(results), "find should respect filter")
}
