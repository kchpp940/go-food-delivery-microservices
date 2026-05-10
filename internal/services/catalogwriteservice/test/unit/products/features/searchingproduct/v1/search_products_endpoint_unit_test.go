//go:build unit
// +build unit

package v1

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtos/v1/fxparams"
	searchingproductsv1 "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/features/searchingproduct/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/features/searchingproduct/v1/dtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/testfixtures/unittest"

	"github.com/stretchr/testify/suite"
)

type searchProductsEndpointUnitTests struct {
	*unittest.UnitTestSharedFixture
	e *echo.Echo
}

func TestSearchProductsEndpointUnit(t *testing.T) {
	suite.Run(
		t,
		&searchProductsEndpointUnitTests{
			UnitTestSharedFixture: unittest.NewUnitTestSharedFixture(t),
		},
	)
}

func (c *searchProductsEndpointUnitTests) SetupTest() {
	c.UnitTestSharedFixture.SetupTest()
	c.e = echo.New()

	handler := searchingproductsv1.NewSearchProductsHandler(
		fxparams.ProductHandlerParams{
			CatalogsDBContext: c.CatalogDBContext,
			Tracer:            c.Tracer,
			RabbitmqProducer:  c.Bus,
			Log:               c.Log,
		},
	)

	c.e.GET("/api/v1/products/search", func(ctx echo.Context) error {
		listQuery, err := utils.GetListQueryFromCtx(ctx)
		if err != nil {
			return err
		}

		searchText := ctx.QueryParam("searchText")

		query, err := searchingproductsv1.NewSearchProductsWithValidation(searchText, listQuery)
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

func (c *searchProductsEndpointUnitTests) TearDownTest() {
	c.UnitTestSharedFixture.TearDownTest()
}

func (c *searchProductsEndpointUnitTests) Test_Endpoint_Should_Return_Pagination_Consistently() {
	searchText := c.Products[0].Name[:3]
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/search?searchText="+searchText+"&page=2&size=5&orderBy=id%20desc", nil)
	rec := httptest.NewRecorder()

	c.e.ServeHTTP(rec, req)

	c.Equal(http.StatusOK, rec.Code)

	var response dtos.SearchProductsResponseDto
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	c.Require().NoError(err)

	c.NotNil(response.Products)
	c.Equal(5, response.Products.Size)
	c.Equal(2, response.Products.Page)
	c.Equal(1, response.Products.TotalPage)
}

func (c *searchProductsEndpointUnitTests) Test_Endpoint_Should_Return_Default_Values_When_No_Pagination_Params() {
	searchText := c.Products[0].Name[:3]
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/search?searchText="+searchText, nil)
	rec := httptest.NewRecorder()

	c.e.ServeHTTP(rec, req)

	c.Equal(http.StatusOK, rec.Code)

	var response dtos.SearchProductsResponseDto
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	c.Require().NoError(err)

	c.NotNil(response.Products)
	c.Equal(10, response.Products.Size)
	c.Equal(1, response.Products.Page)
	c.Equal(1, response.Products.TotalPage)
}

func (c *searchProductsEndpointUnitTests) Test_Endpoint_Should_Clamp_Large_PageSize() {
	searchText := c.Products[0].Name[:3]
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/search?searchText="+searchText+"&size=200", nil)
	rec := httptest.NewRecorder()

	c.e.ServeHTTP(rec, req)

	c.Equal(http.StatusOK, rec.Code)

	var response dtos.SearchProductsResponseDto
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	c.Require().NoError(err)

	c.NotNil(response.Products)
	c.Equal(100, response.Products.Size)
	c.Equal(1, response.Products.Page)
}

func (c *searchProductsEndpointUnitTests) Test_Endpoint_TotalItems_Should_Match_Returned_Items_Count() {
	searchText := c.Products[0].Name
	if strings.Contains(searchText, " ") {
		searchText = searchText[:strings.Index(searchText, " ")]
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/search?searchText="+searchText+"&page=1&size=10", nil)
	rec := httptest.NewRecorder()

	c.e.ServeHTTP(rec, req)

	c.Equal(http.StatusOK, rec.Code)

	var response dtos.SearchProductsResponseDto
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	c.Require().NoError(err)

	c.NotNil(response.Products)
	c.Equal(int64(len(response.Products.Items)), response.Products.TotalItems, "TotalItems should match returned items count")
}

func (c *searchProductsEndpointUnitTests) Test_Endpoint_Should_Return_Empty_Result_When_No_Match() {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/products/search?searchText=NonExistentProductXYZ123", nil)
	rec := httptest.NewRecorder()

	c.e.ServeHTTP(rec, req)

	c.Equal(http.StatusOK, rec.Code)

	var response dtos.SearchProductsResponseDto
	err := json.Unmarshal(rec.Body.Bytes(), &response)
	c.Require().NoError(err)

	c.NotNil(response.Products)
	c.Equal(10, response.Products.Size)
	c.Equal(1, response.Products.Page)
	c.Equal(int64(0), response.Products.TotalItems)
	c.Equal(0, response.Products.TotalPage)
	c.Equal(0, len(response.Products.Items))
}
