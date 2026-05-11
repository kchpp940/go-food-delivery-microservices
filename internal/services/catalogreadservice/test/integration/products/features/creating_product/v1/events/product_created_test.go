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
	externalEvents "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/creating_product/v1/events/integrationevents/externalevents"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/models"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/testfixture/integration"

	"github.com/brianvoe/gofakeit/v6"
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
				Description: gofakeit.EmojiDescription(),
				IsAvailable: true,
				ImageUrl:    gofakeit.URL(),
				ShopId:      uuid.NewV4().String(),
				ShopName:    gofakeit.Company(),
				CreatedAt:   time.Now(),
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

		Convey("Create product in mongo database when a ProductCreated event consumed", func() {
			Convey("When a ProductCreated event consumed", func() {
				pid := uuid.NewV4().String()
				expectedName := gofakeit.Name()
				expectedDescription := gofakeit.AdjectiveDescriptive()
				expectedPrice := gofakeit.Price(150, 6000)
				expectedIsAvailable := true
				expectedImageUrl := gofakeit.URL()
				expectedShopId := uuid.NewV4().String()
				expectedShopName := gofakeit.Company()

				productCreated := &externalEvents.ProductCreatedV1{
					Message:     types.NewMessage(uuid.NewV4().String()),
					ProductId:   pid,
					CreatedAt:   time.Now(),
					Name:        expectedName,
					Price:       expectedPrice,
					Description: expectedDescription,
					IsAvailable: expectedIsAvailable,
					ImageUrl:    expectedImageUrl,
					ShopId:      expectedShopId,
					ShopName:    expectedShopName,
				}

				err := integrationTestSharedFixture.Bus.PublishMessage(ctx, productCreated, nil)
				So(err, ShouldBeNil)

				Convey("It should store product in the mongo database with all fields", func() {
					var product *models.Product

					err = testUtils.WaitUntilConditionMet(func() bool {
						product, err = integrationTestSharedFixture.ProductRepository.GetProductByProductId(ctx, pid)

						return err == nil && product != nil
					})

					So(err, ShouldBeNil)
					So(product, ShouldNotBeNil)
					So(product.ProductId, ShouldEqual, pid)
					So(product.Name, ShouldEqual, expectedName)
					So(product.Description, ShouldEqual, expectedDescription)
					So(product.Price, ShouldEqual, expectedPrice)
					So(product.IsAvailable, ShouldEqual, expectedIsAvailable)
					So(product.ImageUrl, ShouldEqual, expectedImageUrl)
					So(product.ShopId, ShouldEqual, expectedShopId)
					So(product.ShopName, ShouldEqual, expectedShopName)
				})

				Convey("It should store product in redis cache with all fields", func() {
					var product *models.Product
					var cacheProduct *models.Product

					err = testUtils.WaitUntilConditionMet(func() bool {
						product, err = integrationTestSharedFixture.ProductRepository.GetProductByProductId(ctx, pid)
						if err != nil || product == nil {
							return false
						}

						cacheProduct, err = integrationTestSharedFixture.ProductCacheRepository.GetProductById(ctx, product.Id)
						return err == nil && cacheProduct != nil
					})

					So(err, ShouldBeNil)
					So(product, ShouldNotBeNil)
					So(cacheProduct, ShouldNotBeNil)
					So(cacheProduct.ProductId, ShouldEqual, pid)
					So(cacheProduct.Name, ShouldEqual, expectedName)
					So(cacheProduct.Description, ShouldEqual, expectedDescription)
					So(cacheProduct.Price, ShouldEqual, expectedPrice)
					So(cacheProduct.IsAvailable, ShouldEqual, expectedIsAvailable)
					So(cacheProduct.ImageUrl, ShouldEqual, expectedImageUrl)
					So(cacheProduct.ShopId, ShouldEqual, expectedShopId)
					So(cacheProduct.ShopName, ShouldEqual, expectedShopName)
				})
			})
		})

		integrationTestSharedFixture.TearDownTest()
	})

	integrationTestSharedFixture.Log.Info("TearDownSuite started")
	integrationTestSharedFixture.Bus.Stop()
	time.Sleep(1 * time.Second)
}
