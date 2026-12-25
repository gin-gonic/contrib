package jwt

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	jwt_lib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecret = "test-secret"

func signToken(
	t *testing.T,
	method jwt_lib.SigningMethod,
	key any,
	claims jwt_lib.MapClaims,
) string {
	token, err := jwt_lib.NewWithClaims(method, claims).SignedString(key)
	require.NoError(t, err)
	return token
}

func TestAuth(t *testing.T) {
	gin.SetMode(gin.TestMode)

	now := time.Now()
	valid := jwt_lib.MapClaims{"Id": "gopher", "exp": now.Add(time.Hour).Unix()}
	validToken := signToken(t, jwt_lib.SigningMethodHS256, []byte(testSecret), valid)

	tests := []struct {
		name   string
		header string
		query  string
		status int
	}{
		{"valid header", "Bearer " + validToken, "", http.StatusOK},
		{"valid access_token parameter", "", "?access_token=" + validToken, http.StatusOK},
		{"missing token", "", "", http.StatusUnauthorized},
		{"malformed token", "Bearer not-a-token", "", http.StatusUnauthorized},
		{
			"wrong secret",
			"Bearer " + signToken(t, jwt_lib.SigningMethodHS256, []byte("other"), valid),
			"",
			http.StatusUnauthorized,
		},
		{
			"expired",
			"Bearer " + signToken(
				t,
				jwt_lib.SigningMethodHS256,
				[]byte(testSecret),
				jwt_lib.MapClaims{"exp": now.Add(-time.Hour).Unix()},
			),
			"",
			http.StatusUnauthorized,
		},
		{
			"not yet valid",
			"Bearer " + signToken(
				t,
				jwt_lib.SigningMethodHS256,
				[]byte(testSecret),
				jwt_lib.MapClaims{"nbf": now.Add(time.Hour).Unix()},
			),
			"",
			http.StatusUnauthorized,
		},
		{
			"issued in the future",
			"Bearer " + signToken(
				t,
				jwt_lib.SigningMethodHS256,
				[]byte(testSecret),
				jwt_lib.MapClaims{"iat": now.Add(time.Hour).Unix()},
			),
			"",
			http.StatusUnauthorized,
		},
		{
			"unsigned",
			"Bearer " + signToken(
				t,
				jwt_lib.SigningMethodNone,
				jwt_lib.UnsafeAllowNoneSignatureType,
				valid,
			),
			"",
			http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			r := gin.New()
			r.Use(Auth(testSecret))
			r.GET("/", func(c *gin.Context) {
				called = true
				c.Status(http.StatusOK)
			})

			req, err := http.NewRequest(http.MethodGet, "/"+tt.query, nil)
			require.NoError(t, err)
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			assert.Equal(t, tt.status, w.Code)
			assert.Equal(t, tt.status == http.StatusOK, called)
		})
	}
}
