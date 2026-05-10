package queries

import (
	"context"
	"errors"
	"testing"
	"time"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	emptyLogger "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger/empty"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	dtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/dtos/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/read_models"
	orderMocks "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/mocks"

	uuid "github.com/satori/go.uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestMain(m *testing.M) {
	mapper.ClearMappings()
	_ = mapper.CreateMap[*read_models.OrderReadModel, *dtosV1.OrderReadDto]()
	m.Run()
}

func getTestLogger() logger.Logger {
	return emptyLogger.EmptyLogger
}

func getTestTracer() tracing.AppTracer {
	return tracing.NewAppTracer("test-tracer")
}

func TestGetOrderByIdHandler_Handle_Success(t *testing.T) {
	log := getTestLogger()
	mockRepo := new(orderMocks.OrderMongoRepository)
	tracer := getTestTracer()

	handler := NewGetOrderByIdHandler(log, mockRepo, tracer)

	orderId := uuid.NewV4()
	readModelId := uuid.NewV4()

	order := &read_models.OrderReadModel{
		Id:              readModelId.String(),
		OrderId:         orderId.String(),
		AccountEmail:    "test@example.com",
		DeliveryAddress: "123 Test St",
		CreatedAt:       time.Now(),
	}

	mockRepo.On("GetOrderById", mock.Anything, mock.Anything).Return(order, nil)

	query, err := NewGetOrderById(readModelId)
	assert.NoError(t, err)

	result, err := handler.Handle(context.Background(), query)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotNil(t, result.Order)
	assert.Equal(t, readModelId.String(), result.Order.Id)
	mockRepo.AssertExpectations(t)
}

func TestGetOrderByIdHandler_Handle_Success_ByOrderId(t *testing.T) {
	log := getTestLogger()
	mockRepo := new(orderMocks.OrderMongoRepository)
	tracer := getTestTracer()

	handler := NewGetOrderByIdHandler(log, mockRepo, tracer)

	orderId := uuid.NewV4()

	order := &read_models.OrderReadModel{
		Id:              uuid.NewV4().String(),
		OrderId:         orderId.String(),
		AccountEmail:    "test@example.com",
		DeliveryAddress: "123 Test St",
		CreatedAt:       time.Now(),
	}

	mockRepo.On("GetOrderById", mock.Anything, mock.Anything).Return(nil, nil)
	mockRepo.On("GetOrderByOrderId", mock.Anything, mock.Anything).Return(order, nil)

	query, err := NewGetOrderById(orderId)
	assert.NoError(t, err)

	result, err := handler.Handle(context.Background(), query)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.NotNil(t, result.Order)
	assert.Equal(t, orderId.String(), result.Order.OrderId)
	mockRepo.AssertExpectations(t)
}

func TestGetOrderByIdHandler_Handle_NotFound(t *testing.T) {
	log := getTestLogger()
	mockRepo := new(orderMocks.OrderMongoRepository)
	tracer := getTestTracer()

	handler := NewGetOrderByIdHandler(log, mockRepo, tracer)

	orderId := uuid.NewV4()

	mockRepo.On("GetOrderById", mock.Anything, mock.Anything).Return(nil, nil)
	mockRepo.On("GetOrderByOrderId", mock.Anything, mock.Anything).Return(nil, nil)

	query, err := NewGetOrderById(orderId)
	assert.NoError(t, err)

	result, err := handler.Handle(context.Background(), query)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsNotFoundError(err), "expected NotFoundError, got: %T", err)
	mockRepo.AssertExpectations(t)
}

func TestGetOrderByIdHandler_Handle_DatabaseError_GetOrderById(t *testing.T) {
	log := getTestLogger()
	mockRepo := new(orderMocks.OrderMongoRepository)
	tracer := getTestTracer()

	handler := NewGetOrderByIdHandler(log, mockRepo, tracer)

	orderId := uuid.NewV4()
	dbErr := errors.New("connection refused")

	mockRepo.On("GetOrderById", mock.Anything, mock.Anything).Return(nil, dbErr)

	query, err := NewGetOrderById(orderId)
	assert.NoError(t, err)

	result, err := handler.Handle(context.Background(), query)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsApplicationError(err, 500), "expected ApplicationError with 500, got: %T", err)
	assert.False(t, customErrors.IsNotFoundError(err), "should not be NotFoundError")
	mockRepo.AssertExpectations(t)
}

func TestGetOrderByIdHandler_Handle_DatabaseError_GetOrderByOrderId(t *testing.T) {
	log := getTestLogger()
	mockRepo := new(orderMocks.OrderMongoRepository)
	tracer := getTestTracer()

	handler := NewGetOrderByIdHandler(log, mockRepo, tracer)

	orderId := uuid.NewV4()
	dbErr := errors.New("connection refused")

	mockRepo.On("GetOrderById", mock.Anything, mock.Anything).Return(nil, nil)
	mockRepo.On("GetOrderByOrderId", mock.Anything, mock.Anything).Return(nil, dbErr)

	query, err := NewGetOrderById(orderId)
	assert.NoError(t, err)

	result, err := handler.Handle(context.Background(), query)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsApplicationError(err, 500), "expected ApplicationError with 500, got: %T", err)
	assert.False(t, customErrors.IsNotFoundError(err), "should not be NotFoundError")
	mockRepo.AssertExpectations(t)
}
