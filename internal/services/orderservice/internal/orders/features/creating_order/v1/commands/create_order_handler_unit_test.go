//go:build unit
// +build unit

package createOrderCommandV1

import (
	"context"
	"testing"
	"time"

	esmocks "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/es/mocks"
	httpErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger/empty"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	dtosV1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/dtos/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/aggregate"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/value_objects"
	grpcProductsService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto/products"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mapper"
	"github.com/brianvoe/gofakeit/v6"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
)

func initMappings() {
	_ = mapper.CreateCustomMap[*dtosV1.ShopItemDto, *value_objects.ShopItem](
		func(src *dtosV1.ShopItemDto) *value_objects.ShopItem {
			return value_objects.CreateNewShopItem(
				src.ProductId,
				src.Title,
				src.Description,
				src.Quantity,
				src.Price,
			)
		},
	)
	_ = mapper.CreateCustomMap[*value_objects.ShopItem, *dtosV1.ShopItemDto](
		func(src *value_objects.ShopItem) *dtosV1.ShopItemDto {
			return &dtosV1.ShopItemDto{
				ProductId:   src.ProductId(),
				Title:       src.Title(),
				Description: src.Description(),
				Quantity:    src.Quantity(),
				Price:       src.Price(),
			}
		},
	)
}

type MockProductServiceClient struct {
	mock.Mock
}

func (m *MockProductServiceClient) GetProductById(
	ctx context.Context,
	productId string,
) (*grpcProductsService.Product, error) {
	args := m.Called(ctx, productId)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*grpcProductsService.Product), args.Error(1)
}

type CreateOrderHandlerUnitTests struct {
	suite.Suite
	ctx                  context.Context
	handler              *CreateOrderHandler
	aggregateStore       *esmocks.AggregateStore[*aggregate.Order]
	productServiceClient *MockProductServiceClient
	tracer               tracing.AppTracer
}

func TestCreateOrderHandlerUnit(t *testing.T) {
	suite.Run(t, new(CreateOrderHandlerUnitTests))
}

func (s *CreateOrderHandlerUnitTests) SetupTest() {
	initMappings()
	s.ctx = context.Background()
	s.aggregateStore = &esmocks.AggregateStore[*aggregate.Order]{}
	s.productServiceClient = &MockProductServiceClient{}
	s.tracer = tracing.NewAppTracer("test-tracer")

	s.handler = NewCreateOrderHandler(
		empty.EmptyLogger,
		s.aggregateStore,
		s.tracer,
		s.productServiceClient,
	)
}

func (s *CreateOrderHandlerUnitTests) Test_Handle_Should_Create_Order_Successfully_When_Product_Exists_And_Available() {
	productId := gofakeit.UUID()
	product := &grpcProductsService.Product{
		ProductId:   productId,
		Name:        gofakeit.Name(),
		Description: gofakeit.AdjectiveDescriptive(),
		Price:       gofakeit.Price(100, 10000),
		IsAvailable: true,
	}

	s.productServiceClient.On("GetProductById", s.ctx, productId).Return(product, nil)
	s.aggregateStore.On("Store", mock.Anything, mock.Anything, s.ctx).Return(nil, nil)

	command, err := NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId,
				Quantity:    uint64(gofakeit.Number(1, 10)),
				Description: gofakeit.AdjectiveDescriptive(),
				Price:       gofakeit.Price(100, 10000),
				Title:       gofakeit.Name(),
			},
		},
		gofakeit.Email(),
		gofakeit.Address().Address,
		time.Now(),
	)
	s.Require().NoError(err)

	result, err := s.handler.Handle(s.ctx, command)

	s.Assert().NoError(err)
	s.Assert().NotNil(result)
	s.Assert().Equal(command.OrderId, result.OrderId)
	s.productServiceClient.AssertCalled(s.T(), "GetProductById", s.ctx, productId)
	s.aggregateStore.AssertCalled(s.T(), "Store", mock.Anything, mock.Anything, s.ctx)
}

func (s *CreateOrderHandlerUnitTests) Test_Handle_Should_Return_Error_When_Product_Not_Found() {
	productId := gofakeit.UUID()

	s.productServiceClient.On(
		"GetProductById",
		s.ctx,
		productId,
	).Return(
		nil,
		httpErrors.NewNotFoundError("product not found"),
	)

	command, err := NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId,
				Quantity:    uint64(gofakeit.Number(1, 10)),
				Description: gofakeit.AdjectiveDescriptive(),
				Price:       gofakeit.Price(100, 10000),
				Title:       gofakeit.Name(),
			},
		},
		gofakeit.Email(),
		gofakeit.Address().Address,
		time.Now(),
	)
	s.Require().NoError(err)

	result, err := s.handler.Handle(s.ctx, command)

	s.Assert().Error(err)
	s.Assert().Nil(result)
	s.Assert().True(httpErrors.IsNotFoundError(err))
	s.productServiceClient.AssertCalled(s.T(), "GetProductById", s.ctx, productId)
	s.aggregateStore.AssertNotCalled(s.T(), "Store", mock.Anything, mock.Anything, s.ctx)
}

func (s *CreateOrderHandlerUnitTests) Test_Handle_Should_Return_Error_When_Product_Is_Not_Available() {
	productId := gofakeit.UUID()
	product := &grpcProductsService.Product{
		ProductId:   productId,
		Name:        gofakeit.Name(),
		Description: gofakeit.AdjectiveDescriptive(),
		Price:       gofakeit.Price(100, 10000),
		IsAvailable: false,
	}

	s.productServiceClient.On("GetProductById", s.ctx, productId).Return(product, nil)

	command, err := NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId,
				Quantity:    uint64(gofakeit.Number(1, 10)),
				Description: gofakeit.AdjectiveDescriptive(),
				Price:       gofakeit.Price(100, 10000),
				Title:       gofakeit.Name(),
			},
		},
		gofakeit.Email(),
		gofakeit.Address().Address,
		time.Now(),
	)
	s.Require().NoError(err)

	result, err := s.handler.Handle(s.ctx, command)

	s.Assert().Error(err)
	s.Assert().Nil(result)
	s.Assert().True(httpErrors.IsBadRequestError(err))
	s.Assert().Contains(err.Error(), "is not available")
	s.productServiceClient.AssertCalled(s.T(), "GetProductById", s.ctx, productId)
	s.aggregateStore.AssertNotCalled(s.T(), "Store", mock.Anything, mock.Anything, s.ctx)
}

func (s *CreateOrderHandlerUnitTests) Test_Handle_Should_Return_Error_When_Grpc_Service_Unavailable() {
	productId := gofakeit.UUID()

	s.productServiceClient.On(
		"GetProductById",
		s.ctx,
		productId,
	).Return(
		nil,
		httpErrors.NewBadRequestError("catalog service is unavailable"),
	)

	command, err := NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId,
				Quantity:    uint64(gofakeit.Number(1, 10)),
				Description: gofakeit.AdjectiveDescriptive(),
				Price:       gofakeit.Price(100, 10000),
				Title:       gofakeit.Name(),
			},
		},
		gofakeit.Email(),
		gofakeit.Address().Address,
		time.Now(),
	)
	s.Require().NoError(err)

	result, err := s.handler.Handle(s.ctx, command)

	s.Assert().Error(err)
	s.Assert().Nil(result)
	s.Assert().True(httpErrors.IsBadRequestError(err))
	s.Assert().Contains(err.Error(), "unavailable")
	s.productServiceClient.AssertCalled(s.T(), "GetProductById", s.ctx, productId)
	s.aggregateStore.AssertNotCalled(s.T(), "Store", mock.Anything, mock.Anything, s.ctx)
}

func (s *CreateOrderHandlerUnitTests) Test_Handle_Should_Return_Error_When_AggregateStore_Fails() {
	productId := gofakeit.UUID()
	product := &grpcProductsService.Product{
		ProductId:   productId,
		Name:        gofakeit.Name(),
		Description: gofakeit.AdjectiveDescriptive(),
		Price:       gofakeit.Price(100, 10000),
		IsAvailable: true,
	}

	s.productServiceClient.On("GetProductById", s.ctx, productId).Return(product, nil)
	s.aggregateStore.On(
		"Store",
		mock.Anything,
		mock.Anything,
		s.ctx,
	).Return(
		nil,
		httpErrors.NewInternalServerError("error storing aggregate"),
	)

	command, err := NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId,
				Quantity:    uint64(gofakeit.Number(1, 10)),
				Description: gofakeit.AdjectiveDescriptive(),
				Price:       gofakeit.Price(100, 10000),
				Title:       gofakeit.Name(),
			},
		},
		gofakeit.Email(),
		gofakeit.Address().Address,
		time.Now(),
	)
	s.Require().NoError(err)

	result, err := s.handler.Handle(s.ctx, command)

	s.Assert().Error(err)
	s.Assert().Nil(result)
	s.Assert().True(httpErrors.IsInternalServerError(err))
	s.productServiceClient.AssertCalled(s.T(), "GetProductById", s.ctx, productId)
	s.aggregateStore.AssertCalled(s.T(), "Store", mock.Anything, mock.Anything, s.ctx)
}

func (s *CreateOrderHandlerUnitTests) Test_Handle_Should_Verify_All_Products_Before_Storing_Order() {
	productId1 := gofakeit.UUID()
	productId2 := gofakeit.UUID()
	product1 := &grpcProductsService.Product{
		ProductId:   productId1,
		Name:        gofakeit.Name(),
		Description: gofakeit.AdjectiveDescriptive(),
		Price:       gofakeit.Price(100, 10000),
		IsAvailable: true,
	}
	product2 := &grpcProductsService.Product{
		ProductId:   productId2,
		Name:        gofakeit.Name(),
		Description: gofakeit.AdjectiveDescriptive(),
		Price:       gofakeit.Price(100, 10000),
		IsAvailable: true,
	}

	s.productServiceClient.On("GetProductById", s.ctx, productId1).Return(product1, nil)
	s.productServiceClient.On("GetProductById", s.ctx, productId2).Return(product2, nil)
	s.aggregateStore.On("Store", mock.Anything, mock.Anything, s.ctx).Return(nil, nil)

	command, err := NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId1,
				Quantity:    uint64(gofakeit.Number(1, 10)),
				Description: gofakeit.AdjectiveDescriptive(),
				Price:       gofakeit.Price(100, 10000),
				Title:       gofakeit.Name(),
			},
			{
				ProductId:   productId2,
				Quantity:    uint64(gofakeit.Number(1, 10)),
				Description: gofakeit.AdjectiveDescriptive(),
				Price:       gofakeit.Price(100, 10000),
				Title:       gofakeit.Name(),
			},
		},
		gofakeit.Email(),
		gofakeit.Address().Address,
		time.Now(),
	)
	s.Require().NoError(err)

	result, err := s.handler.Handle(s.ctx, command)

	s.Assert().NoError(err)
	s.Assert().NotNil(result)
	s.productServiceClient.AssertCalled(s.T(), "GetProductById", s.ctx, productId1)
	s.productServiceClient.AssertCalled(s.T(), "GetProductById", s.ctx, productId2)
	s.aggregateStore.AssertCalled(s.T(), "Store", mock.Anything, mock.Anything, s.ctx)
}

func (s *CreateOrderHandlerUnitTests) Test_Handle_Should_Not_Store_If_Second_Product_Unavailable() {
	productId1 := gofakeit.UUID()
	productId2 := gofakeit.UUID()
	product1 := &grpcProductsService.Product{
		ProductId:   productId1,
		Name:        gofakeit.Name(),
		Description: gofakeit.AdjectiveDescriptive(),
		Price:       gofakeit.Price(100, 10000),
		IsAvailable: true,
	}
	product2 := &grpcProductsService.Product{
		ProductId:   productId2,
		Name:        gofakeit.Name(),
		Description: gofakeit.AdjectiveDescriptive(),
		Price:       gofakeit.Price(100, 10000),
		IsAvailable: false,
	}

	s.productServiceClient.On("GetProductById", s.ctx, productId1).Return(product1, nil)
	s.productServiceClient.On("GetProductById", s.ctx, productId2).Return(product2, nil)

	command, err := NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId1,
				Quantity:    uint64(gofakeit.Number(1, 10)),
				Description: gofakeit.AdjectiveDescriptive(),
				Price:       gofakeit.Price(100, 10000),
				Title:       gofakeit.Name(),
			},
			{
				ProductId:   productId2,
				Quantity:    uint64(gofakeit.Number(1, 10)),
				Description: gofakeit.AdjectiveDescriptive(),
				Price:       gofakeit.Price(100, 10000),
				Title:       gofakeit.Name(),
			},
		},
		gofakeit.Email(),
		gofakeit.Address().Address,
		time.Now(),
	)
	s.Require().NoError(err)

	result, err := s.handler.Handle(s.ctx, command)

	s.Assert().Error(err)
	s.Assert().Nil(result)
	s.Assert().True(httpErrors.IsBadRequestError(err))
	s.productServiceClient.AssertCalled(s.T(), "GetProductById", s.ctx, productId1)
	s.productServiceClient.AssertCalled(s.T(), "GetProductById", s.ctx, productId2)
	s.aggregateStore.AssertNotCalled(s.T(), "Store", mock.Anything, mock.Anything, s.ctx)
}

func (s *CreateOrderHandlerUnitTests) Test_Handle_Should_Return_Error_For_EventStore_Failure() {
	productId := gofakeit.UUID()
	product := &grpcProductsService.Product{
		ProductId:   productId,
		Name:        gofakeit.Name(),
		Description: gofakeit.AdjectiveDescriptive(),
		Price:       gofakeit.Price(100, 10000),
		IsAvailable: true,
	}

	s.productServiceClient.On("GetProductById", s.ctx, productId).Return(product, nil)
	s.aggregateStore.On(
		"Store",
		mock.Anything,
		mock.Anything,
		s.ctx,
	).Return(
		nil,
		httpErrors.NewApplicationError("error appending to stream"),
	)

	command, err := NewCreateOrder(
		[]*dtosV1.ShopItemDto{
			{
				ProductId:   productId,
				Quantity:    uint64(gofakeit.Number(1, 10)),
				Description: gofakeit.AdjectiveDescriptive(),
				Price:       gofakeit.Price(100, 10000),
				Title:       gofakeit.Name(),
			},
		},
		gofakeit.Email(),
		gofakeit.Address().Address,
		time.Now(),
	)
	s.Require().NoError(err)

	result, err := s.handler.Handle(s.ctx, command)

	s.Assert().Error(err)
	s.Assert().Nil(result)
	s.productServiceClient.AssertCalled(s.T(), "GetProductById", s.ctx, productId)
	s.aggregateStore.AssertCalled(s.T(), "Store", mock.Anything, mock.Anything, s.ctx)
}

func Test_NewCreateOrderHandler(t *testing.T) {
	aggregateStore := &esmocks.AggregateStore[*aggregate.Order]{}
	productServiceClient := &MockProductServiceClient{}
	tracer := tracing.NewAppTracer("test-tracer")

	handler := NewCreateOrderHandler(
		empty.EmptyLogger,
		aggregateStore,
		tracer,
		productServiceClient,
	)

	assert.NotNil(t, handler)
	assert.Equal(t, empty.EmptyLogger, handler.log)
	assert.Equal(t, aggregateStore, handler.aggregateStore)
	assert.Equal(t, tracer, handler.tracer)
	assert.Equal(t, productServiceClient, handler.productServiceClient)
}
