package middleware

import (
	"LedgerDuck/pkg/resp"
	"LedgerDuck/utils"
	"github.com/gin-gonic/gin"
	"strings"
)

func JWTMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			resp.Error(c, "no authorization header")
			c.Abort()
			return
		}
		// 检查格式（Bearer <token>）
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			resp.Unauthorized(c, "token格式错误")
			c.Abort()
			return
		}

		// 解析token
		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			resp.Unauthorized(c, "无效的token: "+err.Error())
			c.Abort()
			return
		}

		// 将用户信息存入上下文，后续处理器可直接获取
		c.Set("userID", claims.UserId)
		c.Next()
	}
}
