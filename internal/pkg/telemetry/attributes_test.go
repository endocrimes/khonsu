package telemetry

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAppAttrString(t *testing.T) {
	t.Parallel()

	attr := AppAttrString("test.key", "value")
	require.Equal(t, "khonsu.test.key", string(attr.Key))
	require.Equal(t, "value", attr.Value.AsString())
}

func TestAppAttrInt(t *testing.T) {
	t.Parallel()

	attr := AppAttrInt("count", 42)
	require.Equal(t, "khonsu.count", string(attr.Key))
	require.Equal(t, int64(42), attr.Value.AsInt64())
}

func TestAppAttrInt64(t *testing.T) {
	t.Parallel()

	attr := AppAttrInt64("count", 42)
	require.Equal(t, "khonsu.count", string(attr.Key))
	require.Equal(t, int64(42), attr.Value.AsInt64())
}

func TestAppAttrFloat64(t *testing.T) {
	t.Parallel()

	attr := AppAttrFloat64("value", 3.14)
	require.Equal(t, "khonsu.value", string(attr.Key))
	require.InDelta(t, 3.14, attr.Value.AsFloat64(), 0.001)
}

func TestAppAttrBool(t *testing.T) {
	t.Parallel()

	attr := AppAttrBool("enabled", true)
	require.Equal(t, "khonsu.enabled", string(attr.Key))
	require.True(t, attr.Value.AsBool())
}

func TestAppAttrStringSlice(t *testing.T) {
	t.Parallel()

	attr := AppAttrStringSlice("tags", []string{"a", "b", "c"})
	require.Equal(t, "khonsu.tags", string(attr.Key))
	require.Equal(t, []string{"a", "b", "c"}, attr.Value.AsStringSlice())
}

func TestAppAttrIntSlice(t *testing.T) {
	t.Parallel()

	attr := AppAttrIntSlice("counts", []int{1, 2, 3})
	require.Equal(t, "khonsu.counts", string(attr.Key))
	require.Equal(t, []int64{1, 2, 3}, attr.Value.AsInt64Slice())
}

func TestAppAttrInt64Slice(t *testing.T) {
	t.Parallel()

	attr := AppAttrInt64Slice("counts", []int64{1, 2, 3})
	require.Equal(t, "khonsu.counts", string(attr.Key))
	require.Equal(t, []int64{1, 2, 3}, attr.Value.AsInt64Slice())
}

func TestAppAttrFloat64Slice(t *testing.T) {
	t.Parallel()

	attr := AppAttrFloat64Slice("values", []float64{1.1, 2.2, 3.3})
	require.Equal(t, "khonsu.values", string(attr.Key))
	require.InDeltaSlice(t, []float64{1.1, 2.2, 3.3}, attr.Value.AsFloat64Slice(), 0.001)
}

func TestAppAttrBoolSlice(t *testing.T) {
	t.Parallel()

	attr := AppAttrBoolSlice("flags", []bool{true, false, true})
	require.Equal(t, "khonsu.flags", string(attr.Key))
	require.Equal(t, []bool{true, false, true}, attr.Value.AsBoolSlice())
}
