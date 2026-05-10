package mongodb

import (
	"context"
	"strings"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/pkg/utils"

	"emperror.dev/errors"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// https://stackoverflow.com/a/23650312/581476

func Paginate[T any](
	ctx context.Context,
	listQuery *utils.ListQuery,
	collection *mongo.Collection,
	filter interface{},
) (*utils.ListResult[T], error) {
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

	orderBy := listQuery.GetOrderBy()
	if orderBy == "" {
		orderBy = "_id DESC"
	}
	findOptions.SetSort(parseSort(orderBy))

	cursor, err := collection.Find(
		ctx,
		filter,
		findOptions,
	)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	var items []T

	// https://www.mongodb.com/docs/drivers/go/current/fundamentals/crud/read-operations/cursor/#retrieve-all-documents
	err = cursor.All(ctx, &items)
	if err != nil {
		return nil, err
	}

	return utils.NewListResult[T](
		items,
		listQuery.GetSize(),
		listQuery.GetPage(),
		count,
	), nil
}

func parseSort(orderBy string) bson.D {
	parts := splitBySpace(orderBy)
	if len(parts) == 0 {
		return bson.D{{Key: "_id", Value: -1}}
	}

	var sort bson.D
	for i := 0; i < len(parts); i += 2 {
		field := parts[i]
		direction := 1
		if i+1 < len(parts) {
			dir := parts[i+1]
			if dir == "DESC" || dir == "desc" || dir == "-1" {
				direction = -1
			}
		}
		sort = append(sort, bson.E{Key: field, Value: direction})
	}
	return sort
}

func splitBySpace(s string) []string {
	result := []string{}
	var current strings.Builder
	for _, r := range s {
		if r == ' ' || r == ',' {
			if current.Len() > 0 {
				result = append(result, current.String())
				current.Reset()
			}
		} else {
			current.WriteRune(r)
		}
	}
	if current.Len() > 0 {
		result = append(result, current.String())
	}
	return result
}
