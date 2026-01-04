package telemetry

import (
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

const attrPrefix = "khonsu."

// WithAttributes returns a SpanStartOption that adds the given attributes to a span.
func WithAttributes(attrs ...attribute.KeyValue) trace.SpanStartOption {
	return trace.WithAttributes(attrs...)
}

// AppAttrString returns a string attribute with the khonsu. prefix.
func AppAttrString(key, value string) attribute.KeyValue {
	return attribute.String(attrPrefix+key, value)
}

// AppAttrInt returns an int attribute with the khonsu. prefix.
func AppAttrInt(key string, value int) attribute.KeyValue {
	return attribute.Int(attrPrefix+key, value)
}

// AppAttrInt64 returns an int64 attribute with the khonsu. prefix.
func AppAttrInt64(key string, value int64) attribute.KeyValue {
	return attribute.Int64(attrPrefix+key, value)
}

// AppAttrFloat64 returns a float64 attribute with the khonsu. prefix.
func AppAttrFloat64(key string, value float64) attribute.KeyValue {
	return attribute.Float64(attrPrefix+key, value)
}

// AppAttrBool returns a bool attribute with the khonsu. prefix.
func AppAttrBool(key string, value bool) attribute.KeyValue {
	return attribute.Bool(attrPrefix+key, value)
}

// AppAttrStringSlice returns a string slice attribute with the khonsu. prefix.
func AppAttrStringSlice(key string, value []string) attribute.KeyValue {
	return attribute.StringSlice(attrPrefix+key, value)
}

// AppAttrIntSlice returns an int slice attribute with the khonsu. prefix.
func AppAttrIntSlice(key string, value []int) attribute.KeyValue {
	return attribute.IntSlice(attrPrefix+key, value)
}

// AppAttrInt64Slice returns an int64 slice attribute with the khonsu. prefix.
func AppAttrInt64Slice(key string, value []int64) attribute.KeyValue {
	return attribute.Int64Slice(attrPrefix+key, value)
}

// AppAttrFloat64Slice returns a float64 slice attribute with the khonsu. prefix.
func AppAttrFloat64Slice(key string, value []float64) attribute.KeyValue {
	return attribute.Float64Slice(attrPrefix+key, value)
}

// AppAttrBoolSlice returns a bool slice attribute with the khonsu. prefix.
func AppAttrBoolSlice(key string, value []bool) attribute.KeyValue {
	return attribute.BoolSlice(attrPrefix+key, value)
}
