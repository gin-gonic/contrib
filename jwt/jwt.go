package jwt

import (
	"github.com/gin-gonic/gin"
	jwt_lib "github.com/golang-jwt/jwt/v5"
	"github.com/golang-jwt/jwt/v5/request"
)

func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		_, err := request.ParseFromRequest(
			c.Request,
			request.OAuth2Extractor,
			func(token *jwt_lib.Token) (any, error) {
				b := []byte(secret)
				return b, nil
			},
			request.WithParser(jwt_lib.NewParser(jwt_lib.WithIssuedAt())),
		)
		if err != nil {
			_ = c.AbortWithError(401, err)
		}
	}
}
