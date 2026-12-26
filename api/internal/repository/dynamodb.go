package repository

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"

	"ai-usage-tracker/internal/model"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type DynamoDB struct {
	client    *dynamodb.Client
	tableName string
}

type dynamoItem struct {
	PK          string  `dynamodbav:"pk"`
	SK          string  `dynamodbav:"sk"`
	DeveloperID string  `dynamodbav:"developer_id"`
	EventID     string  `dynamodbav:"event_id"`
	Tool        string  `dynamodbav:"tool"`
	Quantity    float64 `dynamodbav:"quantity"`
	CostUSD     float64 `dynamodbav:"cost_usd"`
	Timestamp   string  `dynamodbav:"timestamp"`
}

type cursorKey struct {
	PK string `json:"pk"`
	SK string `json:"sk"`
}

func NewDynamoDBRepository(ctx context.Context, endpoint, region, tableName string) (*DynamoDB, error) {
	cfg, err := config.LoadDefaultConfig(
		ctx,
		config.WithRegion(region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider("test", "test", "")),
	)
	if err != nil {
		return nil, fmt.Errorf("load AWS configuration: %w", err)
	}

	client := dynamodb.NewFromConfig(cfg, func(options *dynamodb.Options) {
		if endpoint != "" {
			options.BaseEndpoint = aws.String(endpoint)
		}
	})

	return &DynamoDB{client: client, tableName: tableName}, nil
}

func (r *DynamoDB) SaveEvent(ctx context.Context, event model.Event) error {
	item := dynamoItem{
		PK:          "DEV#" + event.DeveloperID,
		SK:          "EVT#" + event.Timestamp + "#" + event.EventID,
		DeveloperID: event.DeveloperID,
		EventID:     event.EventID,
		Tool:        event.Tool,
		Quantity:    event.Quantity,
		CostUSD:     event.CostUSD,
		Timestamp:   event.Timestamp,
	}
	eventAttributes, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	lockAttributes := map[string]types.AttributeValue{
		"pk": &types.AttributeValueMemberS{Value: "EVENT#" + event.EventID},
		"sk": &types.AttributeValueMemberS{Value: "LOCK"},
	}
	condition := aws.String("attribute_not_exists(pk)")
	_, err = r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{Put: &types.Put{
				TableName:           aws.String(r.tableName),
				Item:                eventAttributes,
				ConditionExpression: condition,
			}},
			{Put: &types.Put{
				TableName:           aws.String(r.tableName),
				Item:                lockAttributes,
				ConditionExpression: condition,
			}},
		},
	})
	if err != nil {
		var canceled *types.TransactionCanceledException
		if errors.As(err, &canceled) {
			return model.ErrDuplicateEvent
		}
		return fmt.Errorf("write event transaction: %w", err)
	}
	return nil
}

func (r *DynamoDB) ListEventsByDeveloper(
	ctx context.Context,
	developerID string,
	limit int,
	cursor string,
) ([]model.Event, string, error) {
	startKey, err := decodeCursor(cursor)
	if err != nil {
		return nil, "", err
	}

	out, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("pk = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: "DEV#" + developerID},
		},
		ExclusiveStartKey: startKey,
		ScanIndexForward:  aws.Bool(false),
		Limit:             aws.Int32(int32(limit)),
	})
	if err != nil {
		return nil, "", fmt.Errorf("query developer events: %w", err)
	}

	var rows []dynamoItem
	if err := attributevalue.UnmarshalListOfMaps(out.Items, &rows); err != nil {
		return nil, "", fmt.Errorf("decode developer events: %w", err)
	}

	events := make([]model.Event, 0, len(rows))
	for _, row := range rows {
		events = append(events, model.Event{
			EventID:     row.EventID,
			DeveloperID: row.DeveloperID,
			Tool:        row.Tool,
			Quantity:    row.Quantity,
			CostUSD:     row.CostUSD,
			Timestamp:   row.Timestamp,
		})
	}

	nextToken, err := encodeCursor(out.LastEvaluatedKey)
	if err != nil {
		return nil, "", err
	}
	return events, nextToken, nil
}

func (r *DynamoDB) ListEventsByMonth(ctx context.Context, developerID, month string) ([]model.Event, error) {
	var events []model.Event
	var lastKey map[string]types.AttributeValue

	for {
		out, err := r.client.Query(ctx, &dynamodb.QueryInput{
			TableName:              aws.String(r.tableName),
			KeyConditionExpression: aws.String("pk = :pk AND begins_with(sk, :month)"),
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":pk":    &types.AttributeValueMemberS{Value: "DEV#" + developerID},
				":month": &types.AttributeValueMemberS{Value: "EVT#" + month},
			},
			ExclusiveStartKey: lastKey,
		})
		if err != nil {
			return nil, fmt.Errorf("query monthly events: %w", err)
		}

		var rows []dynamoItem
		if err := attributevalue.UnmarshalListOfMaps(out.Items, &rows); err != nil {
			return nil, fmt.Errorf("decode monthly events: %w", err)
		}
		for _, row := range rows {
			events = append(events, model.Event{
				EventID:     row.EventID,
				DeveloperID: row.DeveloperID,
				Tool:        row.Tool,
				Quantity:    row.Quantity,
				CostUSD:     row.CostUSD,
				Timestamp:   row.Timestamp,
			})
		}

		if len(out.LastEvaluatedKey) == 0 {
			break
		}
		lastKey = out.LastEvaluatedKey
	}
	return events, nil
}

func (r *DynamoDB) Ping(ctx context.Context) error {
	_, err := r.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(r.tableName),
	})
	return err
}

func decodeCursor(token string) (map[string]types.AttributeValue, error) {
	if token == "" {
		return nil, nil
	}

	data, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return nil, model.ErrInvalidCursor
	}
	var key cursorKey
	if err := json.Unmarshal(data, &key); err != nil || key.PK == "" || key.SK == "" {
		return nil, model.ErrInvalidCursor
	}
	return map[string]types.AttributeValue{
		"pk": &types.AttributeValueMemberS{Value: key.PK},
		"sk": &types.AttributeValueMemberS{Value: key.SK},
	}, nil
}

func encodeCursor(key map[string]types.AttributeValue) (string, error) {
	if len(key) == 0 {
		return "", nil
	}
	pk, pkOK := key["pk"].(*types.AttributeValueMemberS)
	sk, skOK := key["sk"].(*types.AttributeValueMemberS)
	if !pkOK || !skOK {
		return "", errors.New("unexpected DynamoDB pagination key")
	}
	data, err := json.Marshal(cursorKey{PK: pk.Value, SK: sk.Value})
	if err != nil {
		return "", fmt.Errorf("encode pagination cursor: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}
