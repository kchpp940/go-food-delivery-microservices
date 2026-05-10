//go:build unit
// +build unit

package v1

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtos/v1/fxparams"
	gettingproductsv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/features/gettingproducts/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/features/gettingproducts/v1/dtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/testfixtures/unittest"

	"github.com/stretchr/testify/suite"
)

type getProductsEndpointUnitTests struct {
	*unittest.UnitTestSharedFixture
	e *echo.Echo
}

func TestGetProductsEndpointUnit(t *testing.T) {
	suite.Run(
		t,
		&getProductsEndpointUnitTests{
			UnitTestSharedFixture: unittest.NewUnitTestSharedFixture(t),
		},
	)
}

func (c *getProductsEndpointUnitTests) SetupTest() {
	c.UnitTestSharedFixture.SetupTest()
	c.e = echo.New()

	handler := gettingproductsv1.NewGetProductsHandler(
		fxparams.ProductHandlerParams{
			CatalogsDBContext: c.CatalogDBContext,
			Tracer:            c.Tracer,
			RabbitmqProducer:  c.Bus,
			Log:               c.Log,
		},
	)

	c.e.GET("/api/v1/products", func(ctx echo.Context) error {
		listQuery, err := utils.GetListQueryFromCtx(ctx)
		if err != nil {
			return err
		}

		query, err := gettingproductsv1.NewGetProducts(listQuery)
		if err != nil {
			return err
		}

		res, err := handler.Handle(ctx.Request().Context(), query)
		if err != nil {
			return err
		}

		return ctx.JSON(http.StatusOK, res)
	})
}

func (c *getProductsEndpointUnitTests) TearDownTest() {
	c.UnitTestSharedFixture.TearDownTest()
}

func (c *getProductsEndpointUnitTests) Test_Endpoint_Should_Return_Pagination_Consistently() {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products?page=2&size=5&orderBy=id%20desc", nil)
	rec := httptest.NewRecorder()

	c.e.ServeHTTP(rec, req)

	c.Equal(http.StatusOK, rec.Code)

	var response dtos.GetProductsResponseDto
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	c.Require().NoError(err)

	c.NotNil(response.Products)
	c.Equal(5, response.Products.Size)
	c.Equal(2, response.Products.Page)
	c.Equal(int64(2), response.Products.TotalItems)
	c.Equal(1, response.Products.TotalPage)
}

func (c *getProductsEndpointUnitTests) Test_Endpoint_Should_Return_Default_Values_When_No_Params() {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	rec := httptest.NewRecorder()

	c.e.ServeHTTP(rec, req)

	c.Equal(http.StatusOK, rec.Code)

	var response dtos.GetProductsResponseDto
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	c.Require().NoError(err)

	c.NotNil(response.Products)
	c.Equal(10, response.Products.Size)
	c.Equal(1, response.Products.Page)
	c.Equal(int64(2), response.Products.TotalItems)
	c.Equal(1, response.Products.TotalPage)
}

func (c *getProductsEndpointUnitTests) Test_Endpoint_Should_Clamp_Large_PageSize() {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products?size=200", nil)
	rec := httptest.NewRecorder()

	c.e.ServeHTTP(rec, req)

	c.Equal(http.StatusOK, rec.Code)

	var response dtos.GetProductsResponseDto
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	c.Require().NoError(err)

	c.NotNil(response.Products)
	c.Equal(100, response.Products.Size)
	c.Equal(1, response.Products.Page)
	c.Equal(int64(2), response.Products.TotalItems)
	c.Equal(1, response.Products.TotalPage)
}
