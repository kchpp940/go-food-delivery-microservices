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
	externalEvents "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/updating_products/v1/events/integration_events/external_events"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/models"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/testfixture/integration"

	"github.com/brianvoe/gofakeit/v6"
	"github.com/mehdihadeli/go-mediatr"
	uuid "github.com/satori/go.uuid"

	. "github.com/smartystreets/goconvey/convey"
)

func TestProductUpdatedConsumer(t *testing.T) {
	integrationTestSharedFixture := integration.NewIntegrationTestSharedFixture(
		t,
	)
	integrationTestSharedFixture.Bus.Start(context.Background())
	time.Sleep(1 * time.Second)

	Convey("Product Updated Feature", t, func() {
		ctx := context.Background()
		integrationTestSharedFixture.SetupTest()

		Convey("Consume ProductUpdated event by consumer", func() {
			hypothesis := messaging.ShouldConsume[*externalEvents.ProductUpdatedV1](
				ctx,
				integrationTestSharedFixture.Bus,
				nil,
			)

			fakeUpdateProduct := &externalEvents.ProductUpdatedV1{
				Message:     types.NewMessage(uuid.NewV4().String()),
				ProductId:   integrationTestSharedFixture.Items[0].ProductId,
				Name:        gofakeit.Name(),
				Price:       gofakeit.Price(100, 1000),
				Description: gofakeit.EmojiDescription(),
				UpdatedAt:   time.Now(),
			}

			Convey("When a ProductUpdated event consumed", func() {
				err := integrationTestSharedFixture.Bus.PublishMessage(
					ctx,
					fakeUpdateProduct,
					nil,
				)
				So(err, ShouldBeNil)

				Convey(
					"Then it should consume the ProductUpdated event",
					func() {
						hypothesis.Validate(
							ctx,
							"there is no consumed message",
							30*time.Second,
						)
					},
				)
			})
		})

		Convey(
			"Update product in mongo database AND refresh redis cache (with old cache verification) when ProductUpdated event consumed",
			func() {
				Convey("Given a product exists in Mongo and has OLD data in Redis cache", func() {
					existingProduct := integrationTestSharedFixture.Items[0]
					oldName := "OldProductNameBeforeUpdate"
					oldPrice := 99.99

					oldCachedProduct := &models.Product{
						Id:          existingProduct.Id,
						ProductId:   existingProduct.ProductId,
						Name:        oldName,
						Price:       oldPrice,
						Description: "Old Description",
						CreatedAt:   existingProduct.CreatedAt,
						UpdatedAt:   time.Now().Add(-1 * time.Hour),
					}

					err := integrationTestSharedFixture.ProductCacheRepository.PutProduct(
						ctx,
						existingProduct.Id,
						oldCachedProduct,
					)
					So(err, ShouldBeNil)

					cachedBeforeUpdate, err := integrationTestSharedFixture.ProductCacheRepository.GetProductById(
						ctx,
						existingProduct.Id,
					)
					So(err, ShouldBeNil)
					So(cachedBeforeUpdate, ShouldNotBeNil)
					So(cachedBeforeUpdate.Name, ShouldEqual, oldName)
					So(cachedBeforeUpdate.Price, ShouldEqual, oldPrice)

					newName := gofakeit.Name()
					newPrice := gofakeit.Price(150, 6000)
					newDescription := gofakeit.AdjectiveDescriptive()

					Convey("When a ProductUpdated event with NEW data is published", func() {
						productUpdated := &externalEvents.ProductUpdatedV1{
							Message: types.NewMessage(
								uuid.NewV4().String(),
							),
							ProductId:   existingProduct.ProductId,
							Name:        newName,
							Description: newDescription,
							Price:       newPrice,
							UpdatedAt:   time.Now(),
						}

						err = integrationTestSharedFixture.Bus.PublishMessage(
							ctx,
							productUpdated,
							nil,
						)
						So(err, ShouldBeNil)

						Convey("Then Mongo should be updated with NEW data", func() {
							var product *models.Product

							err = testUtils.WaitUntilConditionMet(func() bool {
								product, err = integrationTestSharedFixture.ProductRepository.GetProductByProductId(
									ctx,
									existingProduct.ProductId,
								)

								return product != nil &&
									product.Name == newName
							})

							So(err, ShouldBeNil)
							So(product, ShouldNotBeNil)
							So(product.ProductId, ShouldEqual, existingProduct.ProductId)
							So(product.Name, ShouldEqual, newName)
							So(product.Price, ShouldEqual, newPrice)
							So(product.Description, ShouldEqual, newDescription)
						})

						Convey("Then Redis cache should be OVERWRITTEN with NEW data (old cache replaced)", func() {
							var redisProduct *models.Product

							err = testUtils.WaitUntilConditionMet(func() bool {
								redisProduct, err = integrationTestSharedFixture.ProductCacheRepository.GetProductById(
									ctx,
									existingProduct.Id,
								)
								if err != nil {
									return false
								}

								return redisProduct != nil &&
									redisProduct.Name == newName &&
									redisProduct.Price == newPrice
							})

							So(err, ShouldBeNil)
							So(redisProduct, ShouldNotBeNil)
							So(redisProduct.Name, ShouldEqual, newName)
							So(redisProduct.Name, ShouldNotEqual, oldName)
							So(redisProduct.Price, ShouldEqual, newPrice)
							So(redisProduct.Price, ShouldNotEqual, oldPrice)
							So(redisProduct.ProductId, ShouldEqual, existingProduct.ProductId)
						})

						Convey("Then reading the product via query handler should return NEW data (from cache)", func() {
							id, err := uuid.FromString(existingProduct.Id)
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
									queryResult.Product.Name == newName
							})

							So(err, ShouldBeNil)
							So(queryResult, ShouldNotBeNil)
							So(queryResult.Product, ShouldNotBeNil)
							So(queryResult.Product.Id, ShouldEqual, existingProduct.Id)
							So(queryResult.Product.ProductId, ShouldEqual, existingProduct.ProductId)
							So(queryResult.Product.Name, ShouldEqual, newName)
							So(queryResult.Product.Price, ShouldEqual, newPrice)
						})
					})
				})
			},
		)

		integrationTestSharedFixture.TearDownTest()
	})

	integrationTestSharedFixture.Log.Info("TearDownSuite started")
	integrationTestSharedFixture.Bus.Stop()
	time.Sleep(1 * time.Second)
}
