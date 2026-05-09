//go:build integration
// +build integration

package events

import (
	"context"
	"testing"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/core/messaging/types"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/test/messaging"
	testUtils "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/test/utils"
	getProductByIdDtos "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/get_product_by_id/v1/dtos"
	getProductByIdQueries "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/get_product_by_id/v1/queries"
	externalEvents "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/creating_product/v1/events/integrationevents/externalevents"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/models"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/testfixture/integration"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/mehdihadeli/go-mediatr"
	uuid "github.com/satori/go.uuid"

	. "github.com/smartystreets/goconvey/convey"
)

func TestProductCreatedConsumer(t *testing.T) {
	integrationTestSharedFixture := integration.NewIntegrationTestSharedFixture(t)
	integrationTestSharedFixture.Bus.Start(context.Background())
	time.Sleep(1 * time.Second)

	Convey("Product Created Feature", t, func() {
		integrationTestSharedFixture.SetupTest()
		ctx := context.Background()

		Convey("Consume ProductCreated event by consumer", func() {
			fakeProduct := &externalEvents.ProductCreatedV1{
				Message:     types.NewMessage(uuid.NewV4().String()),
				ProductId:   uuid.NewV4().String(),
				Name:        gofakeit.FirstName(),
				Price:       gofakeit.Price(150, 6000),
				CreatedAt:   time.Now(),
				Description: gofakeit.EmojiDescription(),
			}
			hypothesis := messaging.ShouldConsume[*externalEvents.ProductCreatedV1](
				ctx,
				integrationTestSharedFixture.Bus,
				nil,
			)

			Convey("When a ProductCreated event consumed", func() {
				err := integrationTestSharedFixture.Bus.PublishMessage(ctx, fakeProduct, nil)
				So(err, ShouldBeNil)

				Convey("Then it should consume the ProductCreated event", func() {
					hypothesis.Validate(ctx, "there is no consumed message", 30*time.Second)
				})
			})
		})

		Convey("Create product in mongo database AND populate redis cache when a ProductCreated event consumed", func() {
			Convey("Given a new ProductCreated event with product data", func() {
				pid := uuid.NewV4().String()
				productName := gofakeit.Name()
				productPrice := gofakeit.Price(150, 6000)
				productDescription := gofakeit.AdjectiveDescriptive()
				productCreated := &externalEvents.ProductCreatedV1{
					Message:     types.NewMessage(uuid.NewV4().String()),
					ProductId:   pid,
					CreatedAt:   time.Now(),
					Name:        productName,
					Price:       productPrice,
					Description: productDescription,
				}

				Convey("When the ProductCreated event is published", func() {
					err := integrationTestSharedFixture.Bus.PublishMessage(ctx, productCreated, nil)
					So(err, ShouldBeNil)

					Convey("Then it should store product in the mongo database", func() {
						var product *models.Product

						err = testUtils.WaitUntilConditionMet(func() bool {
							product, err = integrationTestSharedFixture.ProductRepository.GetProductByProductId(ctx, pid)

							return err == nil && product != nil
						})

						So(err, ShouldBeNil)
						So(product, ShouldNotBeNil)
						So(product.ProductId, ShouldEqual, pid)
						So(product.Name, ShouldEqual, productName)
						So(product.Price, ShouldEqual, productPrice)
						So(product.Description, ShouldEqual, productDescription)
					})

					Convey("Then it should also populate product in the redis cache", func() {
						var mongoProduct *models.Product
						var redisProduct *models.Product

						err = testUtils.WaitUntilConditionMet(func() bool {
							mongoProduct, err = integrationTestSharedFixture.ProductRepository.GetProductByProductId(ctx, pid)
							if err != nil || mongoProduct == nil {
								return false
							}

							redisProduct, err = integrationTestSharedFixture.ProductCacheRepository.GetProductById(ctx, mongoProduct.Id)
							if err != nil {
								return false
							}

							return redisProduct != nil
						})

						So(err, ShouldBeNil)
						So(redisProduct, ShouldNotBeNil)
						So(redisProduct.ProductId, ShouldEqual, pid)
						So(redisProduct.Name, ShouldEqual, productName)
						So(redisProduct.Price, ShouldEqual, productPrice)
						So(redisProduct.Description, ShouldEqual, productDescription)
					})

					Convey("Then reading the product via query handler should return the newly created product data", func() {
						var mongoProduct *models.Product

						err = testUtils.WaitUntilConditionMet(func() bool {
							mongoProduct, err = integrationTestSharedFixture.ProductRepository.GetProductByProductId(ctx, pid)
							return err == nil && mongoProduct != nil
						})
						So(err, ShouldBeNil)
						So(mongoProduct, ShouldNotBeNil)

						id, err := uuid.FromString(mongoProduct.Id)
						So(err, ShouldBeNil)

						query, err := getProductByIdQueries.NewGetProductById(id)
						So(err, ShouldBeNil)

						var queryResult *getProductByIdDtos.GetProductByIdResponseDto

						err = testUtils.WaitUntilConditionMet(func() bool {
							queryResult, err = mediatr.Send[*getProductByIdQueries.GetProductById, *getProductByIdDtos.GetProductByIdResponseDto](
								ctx,
								query,
							)
							if err != nil {
								return false
							}

							return queryResult != nil &&
								queryResult.Product != nil &&
								queryResult.Product.Name == productName
						})

						So(err, ShouldBeNil)
						So(queryResult, ShouldNotBeNil)
						So(queryResult.Product, ShouldNotBeNil)
						So(queryResult.Product.Id, ShouldEqual, mongoProduct.Id)
						So(queryResult.Product.ProductId, ShouldEqual, pid)
						So(queryResult.Product.Name, ShouldEqual, productName)
						So(queryResult.Product.Price, ShouldEqual, productPrice)
					})
				})
			})
		})

		integrationTestSharedFixture.TearDownTest()
	})

	integrationTestSharedFixture.Log.Info("TearDownSuite started")
	integrationTestSharedFixture.Bus.Stop()
	time.Sleep(1 * time.Second)
}
