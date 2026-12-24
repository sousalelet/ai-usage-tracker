// package repository isola todo o acesso ao DynamoDB
package repository

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"github.com/sousalelet/ai-usage-tracker/api/internal/domain"
	"github.com/sousalelet/ai-usage-tracker/api/internal/service"
)

const (
	developerPrefix = "DEV#"
	eventPrefix     = "EVT#"
	lockPrefix      = "ID#"
	// largura fixa: assim a ordem alfabética da chave é igual à ordem cronológica.
	sortableTime = "2006-01-02T15:04:05.000000000Z"
)

type item struct {
	PK          string  `dynamodbav:"pk"`
	SK          string  `dynamodbav:"sk"`
	EventID     string  `dynamodbav:"event_id"`
	DeveloperID string  `dynamodbav:"developer_id"`
	Tool        string  `dynamodbav:"tool"`
	Quantity    float64 `dynamodbav:"quantity"`
	CostUSD     float64 `dynamodbav:"cost_usd"`
	Timestamp   string  `dynamodbav:"timestamp"`
}

type DynamoDB struct {
	client *dynamodb.Client
	table  string
}

func NewDynamoDB(client *dynamodb.Client, table string) *DynamoDB {
	return &DynamoDB{client: client, table: table}
}

// ping confirma que a tabela está acessível (usado no /health).
func (r *DynamoDB) Ping(ctx context.Context) error {
	_, err := r.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: &r.table})
	return err
}

// 'save' grava o evento e uma "trava" com o event_id na mesma transação
// se a trava já existe, nada é gravado
func (r *DynamoDB) Save(ctx context.Context, e domain.Event) error {
	ts := e.Timestamp.UTC()
	event, err := attributevalue.MarshalMap(item{
		PK:          developerPrefix + e.DeveloperID,
		SK:          eventPrefix + ts.Format(sortableTime) + "#" + e.EventID,
		EventID:     e.EventID,
		DeveloperID: e.DeveloperID,
		Tool:        e.Tool,
		Quantity:    e.Quantity,
		CostUSD:     e.CostUSD,
		Timestamp:   ts.Format(time.RFC3339Nano),
	})
	if err != nil {
		return fmt.Errorf("serializar evento: %w", err)
	}
	lock := key(lockPrefix+e.EventID, lockPrefix+e.EventID)

	_, err = r.client.TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{
		TransactItems: []types.TransactWriteItem{
			{Put: &types.Put{TableName: &r.table, Item: lock, ConditionExpression: aws.String("attribute_not_exists(pk)")}},
			{Put: &types.Put{TableName: &r.table, Item: event}},
		},
	})
	var canceled *types.TransactionCanceledException
	if errors.As(err, &canceled) && len(canceled.CancellationReasons) > 0 &&
		aws.ToString(canceled.CancellationReasons[0].Code) == "ConditionalCheckFailed" {
		return service.ErrDuplicate
	}
	if err != nil {
		return fmt.Errorf("gravar evento: %w", err)
	}
	return nil
}

// 'list' pede um item a mais que o limite só para saber se existe próxima página
func (r *DynamoDB) List(ctx context.Context, developerID string, limit int, token string) ([]domain.Event, string, error) {
	pk := developerPrefix + developerID
	input := r.query(pk, eventPrefix)
	input.ScanIndexForward = aws.Bool(false) // mais recente primeiro
	if token != "" {
		sk, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil || !strings.HasPrefix(string(sk), eventPrefix) {
			return nil, "", service.ErrInvalidToken
		}
		// O pk vem da URL, então o token não dá acesso a outro developer.
		input.ExclusiveStartKey = key(pk, string(sk))
	}

	items, err := r.collect(ctx, input, limit+1)
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(items) > limit {
		items = items[:limit]
		next = base64.RawURLEncoding.EncodeToString([]byte(items[limit-1].SK))
	}
	events, err := toEvents(items)
	return events, next, err
}

// 'byMonth' usa o prefixo "EVT#2026-12-" da chave de ordenação.
func (r *DynamoDB) ByMonth(ctx context.Context, developerID, month string) ([]domain.Event, error) {
	items, err := r.collect(ctx, r.query(developerPrefix+developerID, eventPrefix+month+"-"), 0)
	if err != nil {
		return nil, err
	}
	return toEvents(items)
}

func (r *DynamoDB) query(pk, skPrefix string) *dynamodb.QueryInput {
	return &dynamodb.QueryInput{
		TableName:              &r.table,
		KeyConditionExpression: aws.String("pk = :pk AND begins_with(sk, :sk)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: pk},
			":sk": &types.AttributeValueMemberS{Value: skPrefix},
		},
	}
}

// collect percorre as páginas do DynamoDB (cada uma tem até 1 MB). max = 0 traz tudo.
func (r *DynamoDB) collect(ctx context.Context, input *dynamodb.QueryInput, max int) ([]item, error) {
	var all []item
	for {
		if max > 0 {
			input.Limit = aws.Int32(int32(max - len(all)))
		}
		out, err := r.client.Query(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("consultar eventos: %w", err)
		}
		var page []item
		if err := attributevalue.UnmarshalListOfMaps(out.Items, &page); err != nil {
			return nil, fmt.Errorf("ler eventos: %w", err)
		}
		all = append(all, page...)
		if len(out.LastEvaluatedKey) == 0 || (max > 0 && len(all) >= max) {
			return all, nil
		}
		input.ExclusiveStartKey = out.LastEvaluatedKey
	}
}

func toEvents(items []item) ([]domain.Event, error) {
	events := make([]domain.Event, 0, len(items))
	for _, i := range items {
		ts, err := time.Parse(time.RFC3339Nano, i.Timestamp)
		if err != nil {
			return nil, fmt.Errorf("timestamp inválido no banco (%s): %w", i.EventID, err)
		}
		events = append(events, domain.Event{
			EventID: i.EventID, DeveloperID: i.DeveloperID, Tool: i.Tool,
			Quantity: i.Quantity, CostUSD: i.CostUSD, Timestamp: ts,
		})
	}
	return events, nil
}

func key(pk, sk string) map[string]types.AttributeValue {
	return map[string]types.AttributeValue{
		"pk": &types.AttributeValueMemberS{Value: pk},
		"sk": &types.AttributeValueMemberS{Value: sk},
	}
}
