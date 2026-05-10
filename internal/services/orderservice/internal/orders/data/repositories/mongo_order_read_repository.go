package repositories

import (
	"context"
	"fmt"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/logger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/mongodb"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing/attribute"
	utils2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/otel/tracing/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/params"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/contracts/repositories"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/orders/models/orders/read_models"

	"emperror.dev/errors"
	uuid "github.com/satori/go.uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	attribute2 "go.opentelemetry.io/otel/attribute"
)

const (
	orderCollection = "orders"
)

type mongoOrderReadRepository struct {
	log          logger.Logger
	mongoOptions *mongodb.MongoDbOptions
	mongoClient  *mongo.Client
	tracer       tracing.AppTracer
}

func NewMongoOrderReadRepository(
	log logger.Logger,
	cfg *mongodb.MongoDbOptions,
	mongoClient *mongo.Client,
	tracer tracing.AppTracer,
) repositories.OrderMongoRepository {
	return &mongoOrderReadRepository{
		log:          log,
		mongoOptions: cfg,
		mongoClient:  mongoClient,
		tracer:       tracer,
	}
}

func (m mongoOrderReadRepository) GetAllOrders(
	ctx context.Context,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*read_models.OrderReadModel], error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.GetAllOrders")
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	result, err := mongodb.Paginate[*read_models.OrderReadModel](ctx, listQuery, collection, nil)
	if err != nil {
		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				"[mongoOrderReadRepository_GetAllOrders.Paginate] error in the paginate",
			),
		)
	}

	m.log.Infow(
		"[mongoOrderReadRepository.GetAllOrders] orders loaded",
		logger.Fields{"OrdersResult": result},
	)

	span.SetAttributes(attribute.Object("OrdersResult", result))

	return result, nil
}

func (m mongoOrderReadRepository) GetUserOrders(
	ctx context.Context,
	queryParams *params.UserOrdersQueryParams,
) (*utils.ListResult[*read_models.OrderReadModel], error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.GetUserOrders")
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	filter := bson.D{{Key: "accountEmail", Value: queryParams.AccountEmail}}

	statusFilter := bson.A{}
	if queryParams.Paid {
		statusFilter = append(statusFilter, bson.D{{Key: "paid", Value: true}})
	}
	if queryParams.Submitted {
		statusFilter = append(statusFilter, bson.D{{Key: "submitted", Value: true}})
	}
	if queryParams.Completed {
		statusFilter = append(statusFilter, bson.D{{Key: "completed", Value: true}})
	}
	if queryParams.Canceled {
		statusFilter = append(statusFilter, bson.D{{Key: "canceled", Value: true}})
	}

	if len(statusFilter) > 0 {
		filter = append(filter, bson.E{Key: "$or", Value: statusFilter})
	}

	if !queryParams.CreatedAtFrom.IsZero() || !queryParams.CreatedAtTo.IsZero() {
		createdAtFilter := bson.D{}
		if !queryParams.CreatedAtFrom.IsZero() {
			createdAtFilter = append(createdAtFilter, bson.E{Key: "$gte", Value: queryParams.CreatedAtFrom})
		}
		if !queryParams.CreatedAtTo.IsZero() {
			createdAtFilter = append(createdAtFilter, bson.E{Key: "$lte", Value: queryParams.CreatedAtTo})
		}
		filter = append(filter, bson.E{Key: "createdAt", Value: createdAtFilter})
	}

	span.SetAttributes(
		attribute2.String("AccountEmail", queryParams.AccountEmail),
		attribute2.Bool("Paid", queryParams.Paid),
		attribute2.Bool("Submitted", queryParams.Submitted),
		attribute2.Bool("Completed", queryParams.Completed),
		attribute2.Bool("Canceled", queryParams.Canceled),
	)

	listQuery := queryParams.ListQuery
	if listQuery == nil {
		listQuery = utils.NewListQuery(10, 1)
	}

	if listQuery.OrderBy == "" {
		listQuery.OrderBy = "-createdAt"
	}

	result, err := m.paginateWithSort(ctx, listQuery, collection, filter)
	if err != nil {
		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				"[mongoOrderReadRepository_GetUserOrders.paginateWithSort] error in the paginate",
			),
		)
	}

	m.log.Infow(
		fmt.Sprintf(
			"[mongoOrderReadRepository.GetUserOrders] orders loaded for user '%s'",
			queryParams.AccountEmail,
		),
		logger.Fields{"OrdersResult": result},
	)

	span.SetAttributes(attribute.Object("OrdersResult", result))

	return result, nil
}

func (m mongoOrderReadRepository) paginateWithSort(
	ctx context.Context,
	listQuery *utils.ListQuery,
	collection *mongo.Collection,
	filter interface{},
) (*utils.ListResult[*read_models.OrderReadModel], error) {
	if filter == nil {
		filter = bson.D{}
	}

	count, err := collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, errors.WrapIf(err, "CountDocuments")
	}

	limit := int64(listQuery.GetLimit())
	skip := int64(listQuery.GetOffset())

	findOptions := &options.FindOptions{
		Limit: &limit,
		Skip:  &skip,
	}

	if listQuery.OrderBy != "" {
		sortOrder := 1
		sortField := listQuery.OrderBy
		if len(sortField) > 0 && sortField[0] == '-' {
			sortOrder = -1
			sortField = sortField[1:]
		}
		findOptions.SetSort(bson.D{{Key: sortField, Value: sortOrder}})
	}

	cursor, err := collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	var items []*read_models.OrderReadModel
	err = cursor.All(ctx, &items)
	if err != nil {
		return nil, err
	}

	return utils.NewListResult[*read_models.OrderReadModel](
		items,
		listQuery.GetSize(),
		listQuery.GetPage(),
		count,
	), nil
}

func (m mongoOrderReadRepository) SearchOrders(
	ctx context.Context,
	searchText string,
	listQuery *utils.ListQuery,
) (*utils.ListResult[*read_models.OrderReadModel], error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.SearchOrders")
	span.SetAttributes(attribute2.String("SearchText", searchText))
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	filter := bson.D{
		{Key: "$or", Value: bson.A{
			bson.D{{Key: "name", Value: primitive.Regex{Pattern: searchText, Options: "gi"}}},
			bson.D{
				{Key: "description", Value: primitive.Regex{Pattern: searchText, Options: "gi"}},
			},
		}},
	}

	result, err := mongodb.Paginate[*read_models.OrderReadModel](ctx, listQuery, collection, filter)
	if err != nil {
		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				"[mongoOrderReadRepository_SearchOrders.Paginate] error in the paginate",
			),
		)
	}
	span.SetAttributes(attribute.Object("OrdersResult", result))

	m.log.Infow(
		fmt.Sprintf(
			"[mongoOrderReadRepository.SearchOrders] orders loaded for search term '%s'",
			searchText,
		),
		logger.Fields{"OrdersResult": result},
	)

	return result, nil
}

func (m mongoOrderReadRepository) GetOrderById(
	ctx context.Context,
	id uuid.UUID,
) (*read_models.OrderReadModel, error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.GetOrderById")
	span.SetAttributes(attribute2.String("Id", id.String()))
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	var order read_models.OrderReadModel
	if err := collection.FindOne(ctx, bson.M{"_id": id.String()}).Decode(&order); err != nil {
		// ErrNoDocuments means that the filter did not match any documents in the collection
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"[mongoOrderReadRepository_GetOrderById.FindOne] can't find the order with id %s into the database.",
					id,
				),
			),
		)
	}
	span.SetAttributes(attribute.Object("Order", order))

	m.log.Infow(
		fmt.Sprintf("[mongoOrderReadRepository.GetOrderById] order with id %s laoded", id.String()),
		logger.Fields{"Order": order, "Id": id},
	)

	return &order, nil
}

func (m mongoOrderReadRepository) GetOrderByOrderId(
	ctx context.Context,
	orderId uuid.UUID,
) (*read_models.OrderReadModel, error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.GetOrderByOrderId")
	span.SetAttributes(attribute2.String("OrderId", orderId.String()))
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	var order read_models.OrderReadModel
	if err := collection.FindOne(ctx, bson.M{"orderId": orderId.String()}).Decode(&order); err != nil {
		// ErrNoDocuments means that the filter did not match any documents in the collection
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"[mongoOrderReadRepository_GetOrderById.FindOne] can't find the order with orderId %s into the database.",
					orderId.String(),
				),
			),
		)
	}
	span.SetAttributes(attribute.Object("Order", order))

	m.log.Infow(
		fmt.Sprintf(
			"[mongoOrderReadRepository.GetOrderById] order with orderId %s laoded",
			orderId.String(),
		),
		logger.Fields{"Order": order, "orderId": orderId},
	)

	return &order, nil
}

func (m mongoOrderReadRepository) CreateOrder(
	ctx context.Context,
	order *read_models.OrderReadModel,
) (*read_models.OrderReadModel, error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.CreateOrder")
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)
	_, err := collection.InsertOne(ctx, order, &options.InsertOneOptions{})
	if err != nil {
		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				"[mongoOrderReadRepository_CreateOrder.InsertOne] error in the inserting order into the database.",
			),
		)
	}
	span.SetAttributes(attribute.Object("Order", order))

	m.log.Infow(
		fmt.Sprintf(
			"[mongoOrderReadRepository.CreateOrder] order with id '%s' created",
			order.OrderId,
		),
		logger.Fields{"Order": order, "Id": order.OrderId},
	)

	return order, nil
}

func (m mongoOrderReadRepository) UpdateOrder(
	ctx context.Context,
	order *read_models.OrderReadModel,
) (*read_models.OrderReadModel, error) {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.UpdateOrder")
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	ops := options.FindOneAndUpdate()
	ops.SetReturnDocument(options.After)
	ops.SetUpsert(true)

	var updated read_models.OrderReadModel
	if err := collection.FindOneAndUpdate(ctx, bson.M{"_id": order.OrderId}, bson.M{"$set": order}, ops).Decode(&updated); err != nil {
		return nil, utils2.TraceStatusFromContext(
			ctx,
			errors.WrapIf(
				err,
				fmt.Sprintf(
					"[mongoOrderReadRepository_UpdateOrder.FindOneAndUpdate] error in updating order with id %s into the database.",
					order.OrderId,
				),
			),
		)
	}
	span.SetAttributes(attribute.Object("Order", order))

	m.log.Infow(
		fmt.Sprintf(
			"[mongoOrderReadRepository.UpdateOrder] order with id '%s' updated",
			order.OrderId,
		),
		logger.Fields{"Order": order, "Id": order.OrderId},
	)

	return &updated, nil
}

func (m mongoOrderReadRepository) DeleteOrderByID(ctx context.Context, uuid uuid.UUID) error {
	ctx, span := m.tracer.Start(ctx, "mongoOrderReadRepository.DeleteOrderByID")
	span.SetAttributes(attribute2.String("Id", uuid.String()))
	defer span.End()

	collection := m.mongoClient.Database(m.mongoOptions.Database).Collection(orderCollection)

	if err := collection.FindOneAndDelete(ctx, bson.M{"_id": uuid.String()}).Err(); err != nil {
		return utils2.TraceStatusFromContext(ctx, errors.WrapIf(err, fmt.Sprintf(
			"[mongoOrderReadRepository_DeleteOrderByID.FindOneAndDelete] error in deleting order with id %d from the database.",
			uuid,
		)))
	}

	m.log.Infow(
		fmt.Sprintf("[mongoOrderReadRepository.DeleteOrderByID] order with id %s deleted", uuid),
		logger.Fields{"Id": uuid},
	)

	return nil
}
