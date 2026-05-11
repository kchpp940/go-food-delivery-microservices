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
	externalEvents "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/features/deleting_products/v1/events/integration_events/external_events"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/products/models"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/testfixture/integration"

	uuid "github.com/satori/go.uuid"

	. "github.com/smartystreets/goconvey/convey"
)

func TestProductDeleted(t *testing.T) {
	integrationTestSharedFixture := integration.NewIntegrationTestSharedFixture(t)
	integrationTestSharedFixture.Bus.Start(context.Background())
	time.Sleep(1 * time.Second)

	Convey("Product Deleted Feature", t, func() {
		ctx := context.Background()
		integrationTestSharedFixture.SetupTest()

		Convey("Consume ProductDeleted event by consumer", func() {
			event := &externalEvents.ProductDeletedV1{
				Message:   types.NewMessage(uuid.NewV4().String()),
				ProductId: integrationTestSharedFixture.Items[0].ProductId,
			}
			hypothesis := messaging.ShouldConsume[*externalEvents.ProductDeletedV1](
				ctx,
				integrationTestSharedFixture.Bus,
				nil,
			)

			Convey("When a ProductDeleted event consumed", func() {
				err := integrationTestSharedFixture.Bus.PublishMessage(
					ctx,
					event,
					nil,
				)
				So(err, ShouldBeNil)

				Convey("Then it should consume the ProductDeleted event", func() {
					hypothesis.Validate(ctx, "there is no consumed message", 30*time.Second)
				})
			})
		})

		Convey("Delete product in mongo database and redis cache when a ProductDeleted event consumed", func() {
			Convey("When a ProductDeleted event consumed", func() {
				existingProduct := integrationTestSharedFixture.Items[0]
				productId := existingProduct.ProductId

				err := integrationTestSharedFixture.ProductCacheRepository.PutProduct(ctx, existingProduct.Id, existingProduct)
				So(err, ShouldBeNil)

				cachedProduct, err := integrationTestSharedFixture.ProductCacheRepository.GetProductById(ctx, existingProduct.Id)
				So(err, ShouldBeNil)
				So(cachedProduct, ShouldNotBeNil)

				productDeleted := &externalEvents.ProductDeletedV1{
					Message:   types.NewMessage(uuid.NewV4().String()),
					ProductId: productId,
				}

				err = integrationTestSharedFixture.Bus.PublishMessage(ctx, productDeleted, nil)
				So(err, ShouldBeNil)

				Convey("It should delete product in the mongo database", func() {
					var p *models.Product

					So(testUtils.WaitUntilConditionMet(func() bool {
						p, err = integrationTestSharedFixture.ProductRepository.GetProductByProductId(
							ctx,
							productId,
						)
						So(err, ShouldBeNil)

						return p == nil
					}), ShouldBeNil)

					So(p, ShouldBeNil)
				})

				Convey("It should delete product in redis cache consistently", func() {
					var p *models.Product
					var cachedProductAfterDelete *models.Product

					So(testUtils.WaitUntilConditionMet(func() bool {
						p, err = integrationTestSharedFixture.ProductRepository.GetProductByProductId(
							ctx,
							productId,
						)
						So(err, ShouldBeNil)

						cachedProductAfterDelete, err = integrationTestSharedFixture.ProductCacheRepository.GetProductById(ctx, existingProduct.Id)
						So(err, ShouldBeNil)

						return p == nil && cachedProductAfterDelete == nil
					}), ShouldBeNil)

					So(p, ShouldBeNil)
					So(cachedProductAfterDelete, ShouldBeNil)
				})
			})
		})

		integrationTestSharedFixture.TearDownTest()
	})

	integrationTestSharedFixture.Log.Info("TearDownSuite started")
	integrationTestSharedFixture.Bus.Stop()
	time.Sleep(1 * time.Second)
}
