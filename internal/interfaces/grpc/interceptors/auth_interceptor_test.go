package interceptors

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestAuthInterceptor_Unary(t *testing.T) {
	tests := []struct {
		name          string
		enabled       bool
		token         string
		allowedTokens []string
		skipAuth      bool
		expectError   bool
		expectedCode  codes.Code
	}{
		{
			name:          "auth disabled",
			enabled:       false,
			token:         "",
			allowedTokens: []string{},
			expectError:   false,
		},
		{
			name:          "valid token",
			enabled:       true,
			token:         "valid-token",
			allowedTokens: []string{"valid-token"},
			expectError:   false,
		},
		{
			name:          "invalid token",
			enabled:       true,
			token:         "invalid-token",
			allowedTokens: []string{"valid-token"},
			expectError:   true,
			expectedCode:  codes.Unauthenticated,
		},
		{
			name:          "no token",
			enabled:       true,
			token:         "",
			allowedTokens: []string{"valid-token"},
			expectError:   true,
			expectedCode:  codes.Unauthenticated,
		},
		{
			name:          "bearer token",
			enabled:       true,
			token:         "Bearer valid-token",
			allowedTokens: []string{"valid-token"},
			expectError:   false,
		},
		{
			name:          "skip auth for health check",
			enabled:       true,
			token:         "",
			allowedTokens: []string{},
			skipAuth:      true,
			expectError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			interceptor := NewAuthInterceptor(tt.enabled, tt.allowedTokens)
			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				return "success", nil
			}

			ctx := context.Background()
			if tt.token != "" || !tt.skipAuth {
				md := metadata.New(map[string]string{
					"authorization": tt.token,
				})
				ctx = metadata.NewIncomingContext(ctx, md)
			}

			method := "/test.Service/Method"
			if tt.skipAuth {
				method = "/monitoring.v1.MonitoringService/GetHealth"
			}

			info := &grpc.UnaryServerInfo{
				FullMethod: method,
			}

			_, err := interceptor.Unary()(ctx, "test", info, handler)

			if tt.expectError {
				assert.Error(t, err)
				if tt.expectedCode != codes.OK {
					s, ok := status.FromError(err)
					assert.True(t, ok)
					assert.Equal(t, tt.expectedCode, s.Code())
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

