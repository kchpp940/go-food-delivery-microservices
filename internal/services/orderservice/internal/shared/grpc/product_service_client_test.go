package grpc

import (
	"context"
	"net"
	"testing"
	"time"

	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger/empty"
	productsService "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/grpc/genproto/products"

	uuid "github.com/satori/go.uuid"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type mockProductsServer struct {
	productsService.UnimplementedProductsServiceServer
	getProductByIdFunc func(ctx context.Context, req *productsService.GetProductByIdReq) (*productsService.GetProductByIdRes, error)
}

func (m *mockProductsServer) GetProductById(
	ctx context.Context,
	req *productsService.GetProductByIdReq,
) (*productsService.GetProductByIdRes, error) {
	if m.getProductByIdFunc != nil {
		return m.getProductByIdFunc(ctx, req)
	}
	return nil, status.Errorf(codes.Unimplemented, "method not implemented")
}

func setupTestServer(
	t *testing.T,
	server *mockProductsServer,
) (*grpc.ClientConn, func()) {
	lis, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	productsService.RegisterProductsServiceServer(grpcServer, server)

	go func() {
		_ = grpcServer.Serve(lis)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	conn, err := grpc.DialContext(
		ctx,
		lis.Addr().String(),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		grpcServer.Stop()
		lis.Close()
		t.Fatalf("failed to dial: %v", err)
	}

	cleanup := func() {
		conn.Close()
		grpcServer.Stop()
		lis.Close()
	}

	return conn, cleanup
}

func TestGrpcProductServiceClient_GetProductById_NotFound(t *testing.T) {
	productId := uuid.NewV4()

	mockServer := &mockProductsServer{
		getProductByIdFunc: func(ctx context.Context, req *productsService.GetProductByIdReq) (*productsService.GetProductByIdRes, error) {
			assert.Equal(t, productId.String(), req.ProductId)
			return nil, status.Errorf(codes.NotFound, "product not found")
		},
	}

	conn, cleanup := setupTestServer(t, mockServer)
	defer cleanup()

	client := &GrpcProductServiceClient{
		client:  productsService.NewProductsServiceClient(conn),
		logger:  empty.EmptyLogger,
		timeout: 5 * time.Second,
	}

	result, err := client.GetProductById(context.Background(), productId)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsNotFoundError(err))
}

func TestGrpcProductServiceClient_GetProductById_DeadlineExceeded(t *testing.T) {
	productId := uuid.NewV4()

	mockServer := &mockProductsServer{
		getProductByIdFunc: func(ctx context.Context, req *productsService.GetProductByIdReq) (*productsService.GetProductByIdRes, error) {
			assert.Equal(t, productId.String(), req.ProductId)
			return nil, status.Errorf(codes.DeadlineExceeded, "deadline exceeded")
		},
	}

	conn, cleanup := setupTestServer(t, mockServer)
	defer cleanup()

	client := &GrpcProductServiceClient{
		client:  productsService.NewProductsServiceClient(conn),
		logger:  empty.EmptyLogger,
		timeout: 5 * time.Second,
	}

	result, err := client.GetProductById(context.Background(), productId)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsBadRequestError(err))
}

func TestGrpcProductServiceClient_GetProductById_Canceled(t *testing.T) {
	productId := uuid.NewV4()

	mockServer := &mockProductsServer{
		getProductByIdFunc: func(ctx context.Context, req *productsService.GetProductByIdReq) (*productsService.GetProductByIdRes, error) {
			assert.Equal(t, productId.String(), req.ProductId)
			return nil, status.Errorf(codes.Canceled, "canceled")
		},
	}

	conn, cleanup := setupTestServer(t, mockServer)
	defer cleanup()

	client := &GrpcProductServiceClient{
		client:  productsService.NewProductsServiceClient(conn),
		logger:  empty.EmptyLogger,
		timeout: 5 * time.Second,
	}

	result, err := client.GetProductById(context.Background(), productId)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsBadRequestError(err))
}

func TestGrpcProductServiceClient_GetProductById_EmptyResponse(t *testing.T) {
	productId := uuid.NewV4()

	mockServer := &mockProductsServer{
		getProductByIdFunc: func(ctx context.Context, req *productsService.GetProductByIdReq) (*productsService.GetProductByIdRes, error) {
			assert.Equal(t, productId.String(), req.ProductId)
			return &productsService.GetProductByIdRes{}, nil
		},
	}

	conn, cleanup := setupTestServer(t, mockServer)
	defer cleanup()

	client := &GrpcProductServiceClient{
		client:  productsService.NewProductsServiceClient(conn),
		logger:  empty.EmptyLogger,
		timeout: 5 * time.Second,
	}

	result, err := client.GetProductById(context.Background(), productId)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsNotFoundError(err))
}

func TestGrpcProductServiceClient_GetProductById_EmptyProduct(t *testing.T) {
	productId := uuid.NewV4()

	mockServer := &mockProductsServer{
		getProductByIdFunc: func(ctx context.Context, req *productsService.GetProductByIdReq) (*productsService.GetProductByIdRes, error) {
			assert.Equal(t, productId.String(), req.ProductId)
			return &productsService.GetProductByIdRes{Product: nil}, nil
		},
	}

	conn, cleanup := setupTestServer(t, mockServer)
	defer cleanup()

	client := &GrpcProductServiceClient{
		client:  productsService.NewProductsServiceClient(conn),
		logger:  empty.EmptyLogger,
		timeout: 5 * time.Second,
	}

	result, err := client.GetProductById(context.Background(), productId)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsNotFoundError(err))
}

func TestGrpcProductServiceClient_GetProductById_Success(t *testing.T) {
	productId := uuid.NewV4()

	mockServer := &mockProductsServer{
		getProductByIdFunc: func(ctx context.Context, req *productsService.GetProductByIdReq) (*productsService.GetProductByIdRes, error) {
			assert.Equal(t, productId.String(), req.ProductId)
			return &productsService.GetProductByIdRes{
				Product: &productsService.Product{
					ProductId:   productId.String(),
					Name:        "Test Product",
					Description: "Test Description",
					Price:       100.0,
				},
			}, nil
		},
	}

	conn, cleanup := setupTestServer(t, mockServer)
	defer cleanup()

	client := &GrpcProductServiceClient{
		client:  productsService.NewProductsServiceClient(conn),
		logger:  empty.EmptyLogger,
		timeout: 5 * time.Second,
	}

	result, err := client.GetProductById(context.Background(), productId)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, productId, result.ProductId)
	assert.Equal(t, "Test Product", result.Name)
	assert.Equal(t, "Test Description", result.Description)
	assert.Equal(t, 100.0, result.Price)
}

func TestGrpcProductServiceClient_GetProductById_InternalServerError(t *testing.T) {
	productId := uuid.NewV4()

	mockServer := &mockProductsServer{
		getProductByIdFunc: func(ctx context.Context, req *productsService.GetProductByIdReq) (*productsService.GetProductByIdRes, error) {
			assert.Equal(t, productId.String(), req.ProductId)
			return nil, status.Errorf(codes.Internal, "internal server error")
		},
	}

	conn, cleanup := setupTestServer(t, mockServer)
	defer cleanup()

	client := &GrpcProductServiceClient{
		client:  productsService.NewProductsServiceClient(conn),
		logger:  empty.EmptyLogger,
		timeout: 5 * time.Second,
	}

	result, err := client.GetProductById(context.Background(), productId)

	assert.Nil(t, result)
	assert.Error(t, err)
	assert.True(t, customErrors.IsInternalServerError(err))
}
