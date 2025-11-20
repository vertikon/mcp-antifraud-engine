package interceptors

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMetricsInterceptor_Unary(t *testing.T) {
	interceptor := NewMetricsInterceptor()

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		time.Sleep(10 * time.Millisecond)
		return "success", nil
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Method",
	}

	start := time.Now()
	resp, err := interceptor.Unary()(context.Background(), "test", info, handler)
	duration := time.Since(start)

	assert.NoError(t, err)
	assert.Equal(t, "success", resp)
	assert.Greater(t, duration, 10*time.Millisecond)
}

func TestMetricsInterceptor_Unary_Error(t *testing.T) {
	interceptor := NewMetricsInterceptor()

	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return nil, status.Error(codes.Internal, "test error")
	}

	info := &grpc.UnaryServerInfo{
		FullMethod: "/test.Service/Method",
	}

	resp, err := interceptor.Unary()(context.Background(), "test", info, handler)

	assert.Error(t, err)
	assert.Nil(t, resp)
	assert.Equal(t, codes.Internal, status.Code(err))
}

func TestMetricsInterceptor_GetMetrics(t *testing.T) {
	interceptor := NewMetricsInterceptor()
	metrics := interceptor.GetMetrics()

	assert.NotNil(t, metrics)
	assert.Contains(t, metrics, "requests_total")
	assert.Contains(t, metrics, "request_duration")
	assert.Contains(t, metrics, "requests_in_flight")
}

