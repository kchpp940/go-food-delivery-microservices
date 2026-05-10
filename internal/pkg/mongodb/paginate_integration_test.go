//go:build integration
// +build integration

package mongodb

import (
	"context"
	"testing"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger/external/fxlog"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger/zap"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/test/containers/testcontainer/mongo"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
)

type TestProduct struct {
	ID   string `bson:"_id"`
	Name string `bson:"name"`
	Price float64 `bson:"price"`
}

func TestPaginate_DefaultSort_ByIdDesc(t *testing.T) {
	ctx := context.Background()

	var mongoClient *mongo.Client

	app := fxtest.New(t,
		config.ModuleFunc(environment.Test),
		zap.Module,
		fxlog.FxLogger,
		core.Module,
		Module,
		fx.Decorate(mongo.MongoContainerOptionsDecorator(t, ctx)),
		fx.Populate(&mongoClient),
	)
	app.RequireStart()
	defer app.RequireStop()

	collection := mongoClient.Database("testdb").Collection("products")

	products := []interface{}{
		TestProduct{ID: "id-1", Name: "Alpha", Price: 100},
		TestProduct{ID: "id-2", Name: "Beta", Price: 200},
		TestProduct{ID: "id-3", Name: "Gamma", Price: 300},
	}
	_, err := collection.InsertMany(ctx, products)
	require.NoError(t, err)

	listQuery := utils.NewListQuery(10, 1)

	result, err := Paginate[TestProduct](ctx, listQuery, collection, nil)
	require.NoError(t, err)

	assert.Equal(t, 10, result.Size)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, int64(3), result.TotalItems)
	assert.Equal(t, 1, result.TotalPage)
	assert.Equal(t, 3, len(result.Items))

	assert.Equal(t, "id-3", result.Items[0].ID, "first item should be id-3 (_id DESC)")
	assert.Equal(t, "id-2", result.Items[1].ID, "second item should be id-2")
	assert.Equal(t, "id-1", result.Items[2].ID, "third item should be id-1")
}

func TestPaginate_WithFilter_CountAndFindUseSameFilter(t *testing.T) {
	ctx := context.Background()

	var mongoClient *mongo.Client

	app := fxtest.New(t,
		config.ModuleFunc(environment.Test),
		zap.Module,
		fxlog.FxLogger,
		core.Module,
		Module,
		fx.Decorate(mongo.MongoContainerOptionsDecorator(t, ctx)),
		fx.Populate(&mongoClient),
	)
	app.RequireStart()
	defer app.RequireStop()

	collection := mongoClient.Database("testdb_filter").Collection("products")

	products := []interface{}{
		TestProduct{ID: "id-1", Name: "Apple", Price: 100},
		TestProduct{ID: "id-2", Name: "Banana", Price: 200},
		TestProduct{ID: "id-3", Name: "Cherry", Price: 150},
		TestProduct{ID: "id-4", Name: "Date", Price: 300},
	}
	_, err := collection.InsertMany(ctx, products)
	require.NoError(t, err)

	filter := bson.M{"price": bson.M{"$lte": 200}}
	listQuery := utils.NewListQuery(10, 1)

	result, err := Paginate[TestProduct](ctx, listQuery, collection, filter)
	require.NoError(t, err)

	assert.Equal(t, 10, result.Size)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, int64(3), result.TotalItems, "total items should be 3 (Apple, Banana, Cherry)")
	assert.Equal(t, 1, result.TotalPage)
	assert.Equal(t, 3, len(result.Items), "should return 3 items matching filter")

	for _, item := range result.Items {
		assert.LessOrEqual(t, item.Price, 200.0, "all items should match filter")
	}
}

func TestPaginate_PaginationCalculations(t *testing.T) {
	ctx := context.Background()

	var mongoClient *mongo.Client

	app := fxtest.New(t,
		config.ModuleFunc(environment.Test),
		zap.Module,
		fxlog.FxLogger,
		core.Module,
		Module,
		fx.Decorate(mongo.MongoContainerOptionsDecorator(t, ctx)),
		fx.Populate(&mongoClient),
	)
	app.RequireStart()
	defer app.RequireStop()

	collection := mongoClient.Database("testdb_pagination").Collection("products")

	var products []interface{}
	for i := 1; i <= 25; i++ {
		products = append(products, TestProduct{
			ID:    string(rune('a' + i - 1)),
			Name:  "Product",
			Price: float64(i),
		})
	}
	_, err := collection.InsertMany(ctx, products)
	require.NoError(t, err)

	tests := []struct {
		name           string
		page           int
		size           int
		expectedItems  int
		expectedTotal  int64
		expectedPages  int
	}{
		{"page 1 size 10", 1, 10, 10, 25, 3},
		{"page 2 size 10", 2, 10, 10, 25, 3},
		{"page 3 size 10", 3, 10, 5, 25, 3},
		{"page 4 size 10 (beyond)", 4, 10, 0, 25, 3},
		{"page 1 size 25", 1, 25, 25, 25, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			listQuery := utils.NewListQuery(tt.size, tt.page)

			result, err := Paginate[TestProduct](ctx, listQuery, collection, nil)
			require.NoError(t, err)

			assert.Equal(t, tt.size, result.Size)
			assert.Equal(t, tt.page, result.Page)
			assert.Equal(t, tt.expectedTotal, result.TotalItems)
			assert.Equal(t, tt.expectedPages, result.TotalPage)
			assert.Equal(t, tt.expectedItems, len(result.Items))
		})
	}
}

func TestPaginate_CustomSort(t *testing.T) {
	ctx := context.Background()

	var mongoClient *mongo.Client

	app := fxtest.New(t,
		config.ModuleFunc(environment.Test),
		zap.Module,
		fxlog.FxLogger,
		core.Module,
		Module,
		fx.Decorate(mongo.MongoContainerOptionsDecorator(t, ctx)),
		fx.Populate(&mongoClient),
	)
	app.RequireStart()
	defer app.RequireStop()

	collection := mongoClient.Database("testdb_customsort").Collection("products")

	products := []interface{}{
		TestProduct{ID: "id-1", Name: "Ccc", Price: 100},
		TestProduct{ID: "id-2", Name: "Aaa", Price: 300},
		TestProduct{ID: "id-3", Name: "Bbb", Price: 200},
	}
	_, err := collection.InsertMany(ctx, products)
	require.NoError(t, err)

	listQuery := utils.NewListQuery(10, 1)
	listQuery.SetOrderBy("name ASC")

	result, err := Paginate[TestProduct](ctx, listQuery, collection, nil)
	require.NoError(t, err)

	assert.Equal(t, 3, len(result.Items))
	assert.Equal(t, "Aaa", result.Items[0].Name)
	assert.Equal(t, "Bbb", result.Items[1].Name)
	assert.Equal(t, "Ccc", result.Items[2].Name)
}

func TestPaginate_EmptyResult(t *testing.T) {
	ctx := context.Background()

	var mongoClient *mongo.Client

	app := fxtest.New(t,
		config.ModuleFunc(environment.Test),
		zap.Module,
		fxlog.FxLogger,
		core.Module,
		Module,
		fx.Decorate(mongo.MongoContainerOptionsDecorator(t, ctx)),
		fx.Populate(&mongoClient),
	)
	app.RequireStart()
	defer app.RequireStop()

	collection := mongoClient.Database("testdb_empty").Collection("products_empty")

	listQuery := utils.NewListQuery(10, 1)

	result, err := Paginate[TestProduct](ctx, listQuery, collection, nil)
	require.NoError(t, err)

	assert.Equal(t, 10, result.Size)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, int64(0), result.TotalItems)
	assert.Equal(t, 0, result.TotalPage)
	assert.Equal(t, 0, len(result.Items))
}

func TestPaginate_FilterMatchesNothing(t *testing.T) {
	ctx := context.Background()

	var mongoClient *mongo.Client

	app := fxtest.New(t,
		config.ModuleFunc(environment.Test),
		zap.Module,
		fxlog.FxLogger,
		core.Module,
		Module,
		fx.Decorate(mongo.MongoContainerOptionsDecorator(t, ctx)),
		fx.Populate(&mongoClient),
	)
	app.RequireStart()
	defer app.RequireStop()

	collection := mongoClient.Database("testdb_nomatch").Collection("products")

	products := []interface{}{
		TestProduct{ID: "id-1", Name: "Alpha", Price: 100},
		TestProduct{ID: "id-2", Name: "Beta", Price: 200},
	}
	_, err := collection.InsertMany(ctx, products)
	require.NoError(t, err)

	filter := bson.M{"price": bson.M{"$gt": 1000}}
	listQuery := utils.NewListQuery(10, 1)

	result, err := Paginate[TestProduct](ctx, listQuery, collection, filter)
	require.NoError(t, err)

	assert.Equal(t, 10, result.Size)
	assert.Equal(t, 1, result.Page)
	assert.Equal(t, int64(0), result.TotalItems, "total should be 0 for no matches")
	assert.Equal(t, 0, result.TotalPage)
	assert.Equal(t, 0, len(result.Items))

	count, err := collection.CountDocuments(ctx, filter)
	require.NoError(t, err)
	assert.Equal(t, int64(0), count, "CountDocuments should match TotalItems")
}
