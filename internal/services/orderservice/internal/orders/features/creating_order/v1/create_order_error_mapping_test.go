package createOrderV1

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/metadata"
	appendResult "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/models/append_result"
	readPosition "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/models/stream_position/read_position"
	expectedStreamVersion "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/models/stream_version"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger/empty"
	mappingsConfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/configurations/mappings"
	createOrderCommandV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/features/creating_order/v1/commands"
	dtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/dtos/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/contracts"

	"go.opentelemetry.io/otel/trace"
	uuid "github.com/satori/go.uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockTracer struct {
	mock.Mock
}

func (m *mockTracer) Start(ctx context.Context, spanName string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	args := m.Called(ctx, spanName, opts)
	if args.Get(0) == nil {
		return ctx, nil
	}
	return args.Get(0).(context.Context), args.Get(1).(trace.Span)
}

type mockAggregateStore struct {
	mock.Mock
}

func (m *mockAggregateStore) Store(aggregate *aggregate.Order, meta metadata.Metadata, ctx context.Context) (*appendResult.AppendEventsResult, error) {
	args := m.Called(aggregate, meta, ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*appendResult.AppendEventsResult), args.Error(1)
}

func (m *mockAggregateStore) StoreWithVersion(aggregate *aggregate.Order, meta metadata.Metadata, expectedVersion expectedStreamVersion.ExpectedStreamVersion, ctx context.Context) (*appendResult.AppendEventsResult, error) {
	args := m.Called(aggregate, meta, expectedVersion, ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*appendResult.AppendEventsResult), args.Error(1)
}

func (m *mockAggregateStore) Load(ctx context.Context, aggregateId uuid.UUID) (*aggregate.Order, error) {
	args := m.Called(ctx, aggregateId)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*aggregate.Order), args.Error(1)
}

func (m *mockAggregateStore) LoadWithReadPosition(ctx context.Context, aggregateId uuid.UUID, position readPosition.StreamReadPosition) (*aggregate.Order, error) {
	args := m.Called(ctx, aggregateId, position)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*aggregate.Order), args.Error(1)
}

func (m *mockAggregateStore) Exists(ctx context.Context, aggregateId uuid.UUID) (bool, error) {
	args := m.Called(ctx, aggregateId)
	return args.Bool(0), args.Error(1)
}

type fakeProductServiceClient struct {
	getProductByIdFunc func(ctx context.Context, productId uuid.UUID) (*contracts.ProductDto, error)
}

func (f *fakeProductServiceClient) GetProductById(ctx context.Context, productId uuid.UUID) (*contracts.ProductDto, error) {
	if f.getProductByIdFunc != nil {
		return f.getProductByIdFunc(ctx, productId)
	}
	return nil, nil
}

func setupTest(t *testing.T) {
	err := mappingsConfig.ConfigureOrdersMappings()
	if err != nil {
		t.Logf("ConfigureOrdersMappings failed (already initialized): %v", err)
	}
}

func TestCreateOrder_ErrorMapping_ProductNotFound(t *testing.T) {
	setupTest(t)

	ctx := context.Background()
	productId := uuid.NewV4()

	mockStore := &mockAggregateStore{}
	mockStore.On("Store", mock.Anything, mock.Anything, mock.Anything).Return(nil, nil).Maybe()

	fakeClient := &fakeProductServiceClient{
		getProductByIdFunc: func(ctx context.Context, id uuid.UUID) (*contracts.ProductDto, error) {
			return nil, customErrors.NewNotFoundErrorWrap(nil, "product not found")
		},
	}

	handler := createOrderCommandV1.NewCreateOrderHandler(
		empty.EmptyLogger,
		mockStore,
		&mockTracer{},
		fakeClient,
	)

	command, err := createOrderCommandV1.NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId,
				Title:       "Test Product",
				Description: "Test Description",
				Quantity:    2,
				Price:       100.0,
			},
		},
		"test@example.com",
		"123 Test St",
		time.Now(),
	)
	assert.NoError(t, err)

	result, err := handler.Handle(ctx, command)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsNotFoundError(err))

	if customErr := customErrors.GetCustomError(err); assert.NotNil(t, customErr) {
		assert.Equal(t, http.StatusNotFound, customErr.Status())
	}

	mockStore.AssertNotCalled(t, "Store", mock.Anything, mock.Anything, mock.Anything)
}

func TestCreateOrder_ErrorMapping_GrpcTimeout(t *testing.T) {
	setupTest(t)

	ctx := context.Background()
	productId := uuid.NewV4()

	mockStore := &mockAggregateStore{}
	mockStore.On("Store", mock.Anything, mock.Anything, mock.Anything).Return(nil, nil).Maybe()

	fakeClient := &fakeProductServiceClient{
		getProductByIdFunc: func(ctx context.Context, id uuid.UUID) (*contracts.ProductDto, error) {
			return nil, customErrors.NewBadRequestErrorWrap(nil, "timeout getting product")
		},
	}

	handler := createOrderCommandV1.NewCreateOrderHandler(
		empty.EmptyLogger,
		mockStore,
		&mockTracer{},
		fakeClient,
	)

	command, err := createOrderCommandV1.NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId,
				Title:       "Test Product",
				Description: "Test Description",
				Quantity:    2,
				Price:       100.0,
			},
		},
		"test@example.com",
		"123 Test St",
		time.Now(),
	)
	assert.NoError(t, err)

	result, err := handler.Handle(ctx, command)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsBadRequestError(err))

	if customErr := customErrors.GetCustomError(err); assert.NotNil(t, customErr) {
		assert.Equal(t, http.StatusBadRequest, customErr.Status())
	}

	mockStore.AssertNotCalled(t, "Store", mock.Anything, mock.Anything, mock.Anything)
}

func TestCreateOrder_ErrorMapping_EmptyProduct(t *testing.T) {
	setupTest(t)

	ctx := context.Background()
	productId := uuid.NewV4()

	mockStore := &mockAggregateStore{}
	mockStore.On("Store", mock.Anything, mock.Anything, mock.Anything).Return(nil, nil).Maybe()

	fakeClient := &fakeProductServiceClient{
		getProductByIdFunc: func(ctx context.Context, id uuid.UUID) (*contracts.ProductDto, error) {
			return nil, nil
		},
	}

	handler := createOrderCommandV1.NewCreateOrderHandler(
		empty.EmptyLogger,
		mockStore,
		&mockTracer{},
		fakeClient,
	)

	command, err := createOrderCommandV1.NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId,
				Title:       "Test Product",
				Description: "Test Description",
				Quantity:    2,
				Price:       100.0,
			},
		},
		"test@example.com",
		"123 Test St",
		time.Now(),
	)
	assert.NoError(t, err)

	result, err := handler.Handle(ctx, command)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsNotFoundError(err))

	if customErr := customErrors.GetCustomError(err); assert.NotNil(t, customErr) {
		assert.Equal(t, http.StatusNotFound, customErr.Status())
	}

	mockStore.AssertNotCalled(t, "Store", mock.Anything, mock.Anything, mock.Anything)
}

func TestCreateOrder_Success(t *testing.T) {
	setupTest(t)

	ctx := context.Background()
	productId := uuid.NewV4()

	mockStore := &mockAggregateStore{}
	mockStore.On("Store", mock.Anything, mock.Anything, mock.Anything).Return(&appendResult.AppendEventsResult{}, nil)

	fakeClient := &fakeProductServiceClient{
		getProductByIdFunc: func(ctx context.Context, id uuid.UUID) (*contracts.ProductDto, error) {
			return &contracts.ProductDto{
				ProductId:   productId,
				Name:        "Test Product",
				Description: "Test Description",
				Price:       100.0,
			}, nil
		},
	}

	handler := createOrderCommandV1.NewCreateOrderHandler(
		empty.EmptyLogger,
		mockStore,
		&mockTracer{},
		fakeClient,
	)

	command, err := createOrderCommandV1.NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId,
				Title:       "Test Product",
				Description: "Test Description",
				Quantity:    2,
				Price:       100.0,
			},
		},
		"test@example.com",
		"123 Test St",
		time.Now(),
	)
	assert.NoError(t, err)

	result, err := handler.Handle(ctx, command)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, command.OrderId, result.OrderId)
	mockStore.AssertCalled(t, "Store", mock.Anything, mock.Anything, mock.Anything)
}
