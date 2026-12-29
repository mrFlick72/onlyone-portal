package kafka

import "github.com/twmb/franz-go/pkg/kgo"

// recordHeaderCarrier lets an OpenTelemetry propagator write the trace context
// into the headers of a Kafka record (propagation.TextMapCarrier).
type recordHeaderCarrier struct {
	record *kgo.Record
}

func (carrier recordHeaderCarrier) Get(key string) string {
	for _, header := range carrier.record.Headers {
		if header.Key == key {
			return string(header.Value)
		}
	}
	return ""
}

func (carrier recordHeaderCarrier) Set(key, value string) {
	for i, header := range carrier.record.Headers {
		if header.Key == key {
			carrier.record.Headers[i].Value = []byte(value)
			return
		}
	}
	carrier.record.Headers = append(carrier.record.Headers, kgo.RecordHeader{Key: key, Value: []byte(value)})
}

func (carrier recordHeaderCarrier) Keys() []string {
	keys := make([]string, 0, len(carrier.record.Headers))
	for _, header := range carrier.record.Headers {
		keys = append(keys, header.Key)
	}
	return keys
}
