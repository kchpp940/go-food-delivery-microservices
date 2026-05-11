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
	externalEvents "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/updating_products/v1/events/integration_events/external_events"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/models"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/testfixture/integration"

	"github.com/brianvoe/gofakeit/v6"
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
				IsAvailable: true,
				ImageUrl:    gofakeit.URL(),
				ShopId:      uuid.NewV4().String(),
				ShopName:    gofakeit.Company(),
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
			"Update product in mongo database when a ProductUpdated event consumed",
			func() {
				Convey("When a ProductUpdated event consumed", func() {
					existingProduct := integrationTestSharedFixture.Items[0]
					expectedName := gofakeit.Name()
					expectedDescription := gofakeit.AdjectiveDescriptive()
					expectedPrice := gofakeit.Price(150, 6000)
					expectedIsAvailable := false
					expectedImageUrl := gofakeit.URL()
					expectedShopId := uuid.NewV4().String()
					expectedShopName := gofakeit.Company()

					productUpdated := &externalEvents.ProductUpdatedV1{
						Message: types.NewMessage(
							uuid.NewV4().String(),
						),
						ProductId:   existingProduct.ProductId,
						Name:        expectedName,
						Description: expectedDescription,
						Price:       expectedPrice,
						IsAvailable: expectedIsAvailable,
						ImageUrl:    expectedImageUrl,
						ShopId:      expectedShopId,
						ShopName:    expectedShopName,
						UpdatedAt:   time.Now(),
					}

					err := integrationTestSharedFixture.Bus.PublishMessage(
						ctx,
						productUpdated,
						nil,
					)
					So(err, ShouldBeNil)

					Convey(
						"Then It should update product in the mongo database with all fields",
						func() {
							var product *models.Product

							err = testUtils.WaitUntilConditionMet(func() bool {
								product, err = integrationTestSharedFixture.ProductRepository.GetProductByProductId(
									ctx,
									existingProduct.ProductId,
								)

								return product != nil &&
									product.Name == expectedName
							})

							So(err, ShouldBeNil)
							So(product, ShouldNotBeNil)
							So(product.ProductId, ShouldEqual, existingProduct.ProductId)
							So(product.Name, ShouldEqual, expectedName)
							So(product.Description, ShouldEqual, expectedDescription)
							So(product.Price, ShouldEqual, expectedPrice)
							So(product.IsAvailable, ShouldEqual, expectedIsAvailable)
							So(product.ImageUrl, ShouldEqual, expectedImageUrl)
							So(product.ShopId, ShouldEqual, expectedShopId)
							So(product.ShopName, ShouldEqual, expectedShopName)
						},
					)

					Convey(
						"Then It should update product in redis cache with all fields",
						func() {
							var product *models.Product
							var cacheProduct *models.Product

							err = testUtils.WaitUntilConditionMet(func() bool {
								product, err = integrationTestSharedFixture.ProductRepository.GetProductByProductId(
									ctx,
									existingProduct.ProductId,
								)
								if err != nil || product == nil || product.Name != expectedName {
									return false
								}

								cacheProduct, err = integrationTestSharedFixture.ProductCacheRepository.GetProductById(ctx, product.Id)
								return err == nil && cacheProduct != nil && cacheProduct.Name == expectedName
							})

							So(err, ShouldBeNil)
							So(product, ShouldNotBeNil)
							So(cacheProduct, ShouldNotBeNil)
							So(cacheProduct.ProductId, ShouldEqual, existingProduct.ProductId)
							So(cacheProduct.Name, ShouldEqual, expectedName)
							So(cacheProduct.Description, ShouldEqual, expectedDescription)
							So(cacheProduct.Price, ShouldEqual, expectedPrice)
							So(cacheProduct.IsAvailable, ShouldEqual, expectedIsAvailable)
							So(cacheProduct.ImageUrl, ShouldEqual, expectedImageUrl)
							So(cacheProduct.ShopId, ShouldEqual, expectedShopId)
							So(cacheProduct.ShopName, ShouldEqual, expectedShopName)
						},
					)
				})
			},
		)

		integrationTestSharedFixture.TearDownTest()
	})

	integrationTestSharedFixture.Log.Info("TearDownSuite started")
	integrationTestSharedFixture.Bus.Stop()
	time.Sleep(1 * time.Second)
}
