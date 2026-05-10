package v1

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger/empty"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/configurations/mappings"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/searching_products/v1/queries"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/trace"
)

type MockProductRepository struct {
	mock.Mock
}

func (m *MockProductRepository) GetAllProducts(
	ctx context.Context,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*models.Product], error) {
	args := m.Called(ctx, listQuery)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*utils.ListResult[*models.Product]), args.Error(1)
}

func (m *MockProductRepository) SearchProducts(
	ctx context.Context,
	searchText string,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*models.Product], error) {
	args := m.Called(ctx, searchText, listQuery)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*utils.ListResult[*models.Product]), args.Error(1)
}

func (m *MockProductRepository) GetProductById(ctx context.Context, uuid string) (*models.Product, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockProductRepository) GetProductByProductId(ctx context.Context, uuid string) (*models.Product, error) {
	args := m.Called(ctx, uuid)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockProductRepository) CreateProduct(ctx context.Context, product *models.Product) (*models.Product, error) {
	args := m.Called(ctx, product)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockProductRepository) UpdateProduct(ctx context.Context, product *models.Product) (*models.Product, error) {
	args := m.Called(ctx, product)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockProductRepository) DeleteProductByID(ctx context.Context, uuid string) error {
	args := m.Called(ctx, uuid)
	return args.Error(0)
}

func setupTest(t *testing.T) *queries.SearchProductsHandler {
	err := mappings.ConfigureProductsMappings()
	require.NoError(t, err)

	mockRepo := &MockProductRepository{}
	log := empty.EmptyLogger
	nopTracerProvider := trace.NewNoopTracerProvider()
	tracer := nopTracerProvider.Tracer("test")

	handler := queries.NewSearchProductsHandler(log, mockRepo, tracer)
	return handler
}

func TestSearchProductsHandler_Handle_Success(t *testing.T) {
	err := mappings.ConfigureProductsMappings()
	require.NoError(t, err)
	defer mapper.ClearMappings()

	mockRepo := &MockProductRepository{}
	log := empty.EmptyLogger
	nopTracerProvider := trace.NewNoopTracerProvider()
	tracer := nopTracerProvider.Tracer("test")

	products := []*models.Product{
		{
			ProductId:   "test-id-1",
			Name:        "Test Product",
			Description: "Test Description",
			Price:       99.99,
		},
	}

	listQuery := utils.NewListQuery(10, 1)
	mockResult := utils.NewListResult(products, 10, 1, 1)

	mockRepo.On(
		"SearchProducts",
		mock.Anything,
		"Test",
		listQuery,
	).Return(mockResult, nil)

	handler := queries.NewSearchProductsHandler(log, mockRepo, tracer)
	query := &queries.SearchProducts{
		SearchText: "Test",
		ListQuery:  listQuery,
	}

	ctx := context.Background()
	result, err := handler.Handle(ctx, query)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.Products)

	assert.Equal(t, 1, len(result.Products.Items))
	assert.Equal(t, 10, result.Products.Size)
	assert.Equal(t, 1, result.Products.Page)
	assert.Equal(t, int64(1), result.Products.TotalItems)
	assert.Equal(t, 1, result.Products.TotalPage)

	mockRepo.AssertExpectations(t)
}

func TestSearchProductsHandler_Handle_EmptyResult(t *testing.T) {
	err := mappings.ConfigureProductsMappings()
	require.NoError(t, err)
	defer mapper.ClearMappings()

	mockRepo := &MockProductRepository{}
	log := empty.EmptyLogger
	nopTracerProvider := trace.NewNoopTracerProvider()
	tracer := nopTracerProvider.Tracer("test")

	listQuery := utils.NewListQuery(10, 1)
	mockResult := utils.NewListResult([]*models.Product{}, 10, 1, 0)

	mockRepo.On(
		"SearchProducts",
		mock.Anything,
		"NonExistent",
		listQuery,
	).Return(mockResult, nil)

	handler := queries.NewSearchProductsHandler(log, mockRepo, tracer)
	query := &queries.SearchProducts{
		SearchText: "NonExistent",
		ListQuery:  listQuery,
	}

	ctx := context.Background()
	result, err := handler.Handle(ctx, query)

	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotNil(t, result.Products)

	assert.Equal(t, 0, len(result.Products.Items))
	assert.Equal(t, 10, result.Products.Size)
	assert.Equal(t, 1, result.Products.Page)
	assert.Equal(t, int64(0), result.Products.TotalItems)
	assert.Equal(t, 0, result.Products.TotalPage)

	mockRepo.AssertExpectations(t)
}

func TestSearchProductsHandler_Handle_PaginationConsistency(t *testing.T) {
	err := mappings.ConfigureProductsMappings()
	require.NoError(t, err)
	defer mapper.ClearMappings()

	tests := []struct {
		name              string
		page              int
		size              int
		totalItems        int64
		expectedTotalPage int
		expectedItems     int
	}{
		{"page 1 size 10 total 100", 1, 10, 100, 10, 10},
		{"page 3 size 10 total 100", 3, 10, 100, 10, 10},
		{"page 10 size 10 total 100", 10, 10, 100, 10, 10},
		{"page 1 size 5 total 7", 1, 5, 7, 2, 5},
		{"page 2 size 5 total 7", 2, 5, 7, 2, 2},
		{"page 1 size 1 total 0", 1, 1, 0, 0, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := &MockProductRepository{}
			log := empty.EmptyLogger
			nopTracerProvider := trace.NewNoopTracerProvider()
			tracer := nopTracerProvider.Tracer("test")

			var products []*models.Product
			for i := 0; i < tt.expectedItems; i++ {
				products = append(products, &models.Product{
					ProductId: "test-id",
					Name:      "Product",
				})
			}

			listQuery := utils.NewListQuery(tt.size, tt.page)
			mockResult := utils.NewListResult(products, tt.size, tt.page, tt.totalItems)

			mockRepo.On(
				"SearchProducts",
				mock.Anything,
				"test",
				listQuery,
			).Return(mockResult, nil).Once()

			handler := queries.NewSearchProductsHandler(log, mockRepo, tracer)
			query := &queries.SearchProducts{
				SearchText: "test",
				ListQuery:  listQuery,
			}

			ctx := context.Background()
			result, err := handler.Handle(ctx, query)

			require.NoError(t, err)
			require.NotNil(t, result)
			require.NotNil(t, result.Products)

			assert.Equal(t, tt.size, result.Products.Size)
			assert.Equal(t, tt.page, result.Products.Page)
			assert.Equal(t, tt.totalItems, result.Products.TotalItems)
			assert.Equal(t, tt.expectedTotalPage, result.Products.TotalPage)
			assert.Equal(t, tt.expectedItems, len(result.Products.Items))
		})
	}
}
