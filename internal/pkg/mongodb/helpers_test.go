package mongodb

import (
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"

	"github.com/stretchr/testify/assert"
	"go.mongodb.org/mongo-driver/bson"
)

func TestParseSort(t *testing.T) {
	tests := []struct {
		name     string
		orderBy  string
		expected bson.D
	}{
		{
			name:     "empty string returns default",
			orderBy:  "",
			expected: bson.D{{Key: "_id", Value: -1}},
		},
		{
			name:     "single field ascending",
			orderBy:  "name",
			expected: bson.D{{Key: "name", Value: 1}},
		},
		{
			name:     "single field explicit ascending",
			orderBy:  "name ASC",
			expected: bson.D{{Key: "name", Value: 1}},
		},
		{
			name:     "single field descending",
			orderBy:  "name DESC",
			expected: bson.D{{Key: "name", Value: -1}},
		},
		{
			name:     "lowercase desc",
			orderBy:  "name desc",
			expected: bson.D{{Key: "name", Value: -1}},
		},
		{
			name:     "multiple fields",
			orderBy:  "name ASC, age DESC",
			expected: bson.D{{Key: "name", Value: 1}, {Key: "age", Value: -1}},
		},
		{
			name:     "numeric sort value -1",
			orderBy:  "name -1",
			expected: bson.D{{Key: "name", Value: -1}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := parseSort(tt.orderBy)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSplitBySpace(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []string
	}{
		{
			name:     "empty string",
			input:    "",
			expected: []string{},
		},
		{
			name:     "single word",
			input:    "name",
			expected: []string{"name"},
		},
		{
			name:     "space separated",
			input:    "name ASC",
			expected: []string{"name", "ASC"},
		},
		{
			name:     "comma separated",
			input:    "name,age",
			expected: []string{"name", "age"},
		},
		{
			name:     "mixed separators",
			input:    "name ASC, age DESC",
			expected: []string{"name", "ASC", "age", "DESC"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := splitBySpace(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestListQuery_ForMongoDB(t *testing.T) {
	tests := []struct {
		name           string
		size           int
		page           int
		expectedLimit  int
		expectedOffset int
	}{
		{
			name:           "normal pagination",
			size:           10,
			page:           2,
			expectedLimit:  10,
			expectedOffset: 10,
		},
		{
			name:           "page 1 offset 0",
			size:           20,
			page:           1,
			expectedLimit:  20,
			expectedOffset: 0,
		},
		{
			name:           "negative size normalized",
			size:           -5,
			page:           1,
			expectedLimit:  10,
			expectedOffset: 0,
		},
		{
			name:           "zero page normalized",
			size:           10,
			page:           0,
			expectedLimit:  10,
			expectedOffset: 0,
		},
		{
			name:           "size exceeds max",
			size:           500,
			page:           1,
			expectedLimit:  100,
			expectedOffset: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := utils.NewListQuery(tt.size, tt.page)

			assert.Equal(t, tt.expectedLimit, q.GetLimit())
			assert.Equal(t, tt.expectedOffset, q.GetOffset())
		})
	}
}
