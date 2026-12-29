package kafka

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/mrflick72/budget/budget-api/domain/budget/expense"
	"github.com/mrflick72/onlyone-portal/core-services/golang-web-framework/logging"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

const testTopic = "budget-api.expense"

// recordingProducer stands in for the Kafka client, so no broker is needed.
type recordingProducer struct {
	records []*kgo.Record
	err     error
}

func (producer *recordingProducer) ProduceSync(_ context.Context, records ...*kgo.Record) kgo.ProduceResults {
	producer.records = append(producer.records, records...)
	results := make(kgo.ProduceResults, 0, len(records))
	for _, record := range records {
		results = append(results, kgo.ProduceResult{Record: record, Err: producer.err})
	}
	return results
}

func newPublisherWith(producer recordProducer) *KafkaBudgetExpenseEventPublisher {
	return &KafkaBudgetExpenseEventPublisher{
		Topic:  testTopic,
		Client: producer,
		logger: logging.GetLoggerInstanceForComponentByTypeName("publisher-test"),
	}
}

// installTracing sets the OTel globals for one test. The tests using it must
// not run in parallel.
func installTracing(t *testing.T, provider trace.TracerProvider, propagator propagation.TextMapPropagator) {
	t.Helper()
	originalProvider, originalPropagator := otel.GetTracerProvider(), otel.GetTextMapPropagator()
	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(propagator)
	t.Cleanup(func() {
		otel.SetTracerProvider(originalProvider)
		otel.SetTextMapPropagator(originalPropagator)
	})
}

func enableTracing(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	recorder := tracetest.NewSpanRecorder()
	installTracing(t, sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)), propagation.TraceContext{})
	return recorder
}

func traceparentOf(span trace.SpanContext) string {
	return "00-" + span.TraceID().String() + "-" + span.SpanID().String() + "-" + span.TraceFlags().String()
}

func TestPublishedRecordCarriesTheProducerSpanChildOfTheCallers(t *testing.T) {
	type publish func(expense.BudgetExpenseEventPublisher, context.Context, expense.BudgetExpense) error
	for action, publishFor := range map[string]publish{
		CreateAction: expense.BudgetExpenseEventPublisher.CreateBudgetExpense,
		UpdateAction: expense.BudgetExpenseEventPublisher.UpdateBudgetExpense,
		DeleteAction: expense.BudgetExpenseEventPublisher.DeleteBudgetExpense,
	} {
		t.Run(action, func(t *testing.T) {
			// the publisher exists before the providers do: the order must not matter
			producer := &recordingProducer{}
			publisher := newPublisherWith(producer)
			recorder := enableTracing(t)

			ctx, caller := otel.Tracer("test").Start(context.Background(), "request")
			require.NoError(t, publishFor(publisher, ctx, aBudgetExpense()))

			require.Len(t, recorder.Ended(), 1)
			span := recorder.Ended()[0]
			assert.Equal(t, "budget-api.expense publish", span.Name())
			assert.Equal(t, trace.SpanKindProducer, span.SpanKind())
			assert.Equal(t, caller.SpanContext().TraceID(), span.SpanContext().TraceID())
			assert.Equal(t, caller.SpanContext().SpanID(), span.Parent().SpanID())
			assert.Equal(t, codes.Unset, span.Status().Code)
			// nothing of the expense or of the user
			assert.ElementsMatch(t, []attribute.KeyValue{
				attribute.String("messaging.system", "kafka"),
				attribute.String("messaging.destination.name", testTopic),
			}, span.Attributes())

			require.Len(t, producer.records, 1)
			assert.Equal(t, []kgo.RecordHeader{
				{Key: "traceparent", Value: []byte(traceparentOf(span.SpanContext()))},
			}, producer.records[0].Headers)
		})
	}
}

func TestPublishOutsideARequestStartsATraceOfItsOwn(t *testing.T) {
	recorder := enableTracing(t)
	producer := &recordingProducer{}

	require.NoError(t, newPublisherWith(producer).CreateBudgetExpense(context.Background(), aBudgetExpense()))

	require.Len(t, recorder.Ended(), 1)
	assert.False(t, recorder.Ended()[0].Parent().IsValid())
	assert.Len(t, producer.records, 1)
}

func TestFailedPublishMarksTheSpanAsFailed(t *testing.T) {
	recorder := enableTracing(t)
	failure := errors.New("broker is down")

	err := newPublisherWith(&recordingProducer{err: failure}).CreateBudgetExpense(context.Background(), aBudgetExpense())

	assert.ErrorIs(t, err, failure)
	require.Len(t, recorder.Ended(), 1)
	assert.Equal(t, codes.Error, recorder.Ended()[0].Status().Code)
}

func TestPublishWithTracingOffAddsNoHeaders(t *testing.T) {
	installTracing(t, noop.NewTracerProvider(), propagation.NewCompositeTextMapPropagator())
	producer := &recordingProducer{}

	require.NoError(t, newPublisherWith(producer).CreateBudgetExpense(context.Background(), aBudgetExpense()))

	require.Len(t, producer.records, 1)
	assert.Empty(t, producer.records[0].Headers)
	assert.Equal(t, testTopic, producer.records[0].Topic)
	var published BudgetExpenseEvent
	require.NoError(t, json.Unmarshal(producer.records[0].Value, &published))
	assert.Equal(t, newBudgetExpenseEvent(CreateAction, aBudgetExpense()), published)
}
