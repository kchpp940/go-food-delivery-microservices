package v1

import (
	"context"
	"fmt"
	"reflect"
	"strings"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/cqrs"
	customErrors "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/http/httperrors/customerrors"
	reflectionHelper "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/reflection/reflectionhelper"
	typeMapper "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/reflection/typemapper"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	datamodel "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/data/datamodels"
	dto "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtos/v1"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/dtos/v1/fxparams"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/features/searchingproduct/v1/dtos"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/products/models"

	"github.com/iancoleman/strcase"
	"github.com/mehdihadeli/go-mediatr"
	"gorm.io/gorm"
)

type searchProductsHandler struct {
	fxparams.ProductHandlerParams
}

func NewSearchProductsHandler(
	params fxparams.ProductHandlerParams,
) cqrs.RequestHandlerWithRegisterer[*SearchProducts, *dtos.SearchProductsResponseDto] {
	return &searchProductsHandler{
		ProductHandlerParams: params,
	}
}

func (c *searchProductsHandler) RegisterHandler() error {
	return mediatr.RegisterRequestHandler[*SearchProducts, *dtos.SearchProductsResponseDto](
		c,
	)
}

func (c *searchProductsHandler) Handle(
	ctx context.Context,
	query *SearchProducts,
) (*dtos.SearchProductsResponseDto, error) {
	dbQuery := c.prepareSearchDBQuery(query)

	var totalRows int64
	if err := dbQuery.WithContext(ctx).Count(&totalRows).Error; err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in counting products",
		)
	}

	orderBy := query.ListQuery.GetOrderBy()
	if orderBy == "" {
		orderBy = "id DESC"
	}

	var items []*models.Product
	if err := dbQuery.WithContext(ctx).
		Offset(query.ListQuery.GetOffset()).
		Limit(query.ListQuery.GetLimit()).
		Order(orderBy).
		Find(&items).Error; err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in searching products in the repository",
		)
	}

	listResult := utils.NewListResult(
		items,
		query.ListQuery.GetSize(),
		query.ListQuery.GetPage(),
		totalRows,
	)

	listResultDto, err := utils.ListResultToListResultDto[*dto.ProductDto](
		listResult,
	)
	if err != nil {
		return nil, customErrors.NewApplicationErrorWrap(
			err,
			"error in the mapping ListResultToListResultDto",
		)
	}

	c.Log.Info("products fetched")

	return &dtos.SearchProductsResponseDto{Products: listResultDto}, nil
}

func (c *searchProductsHandler) prepareSearchDBQuery(
	query *SearchProducts,
) *gorm.DB {
	fields := reflectionHelper.GetAllFields(
		typeMapper.GetGenericTypeByT[*datamodel.ProductDataModel](),
	)

	dbQuery := c.CatalogsDBContext.DB().Model(&datamodel.ProductDataModel{})

	var stringFields []reflect.StructField
	for _, field := range fields {
		if field.Type.Kind() == reflect.String {
			stringFields = append(stringFields, field)
		}
	}

	if len(stringFields) == 0 {
		return dbQuery
	}

	firstField := stringFields[0]
	firstCondition := fmt.Sprintf("%s LIKE ?", strcase.ToSnake(firstField.Name))
	firstValue := "%" + strings.ToLower(query.SearchText) + "%"

	dbQuery = dbQuery.Where(firstCondition, firstValue)

	for _, field := range stringFields[1:] {
		condition := fmt.Sprintf("%s LIKE ?", strcase.ToSnake(field.Name))
		value := "%" + strings.ToLower(query.SearchText) + "%"
		dbQuery = dbQuery.Or(condition, value)
	}

	return dbQuery
}
