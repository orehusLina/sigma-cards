package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

const idempotencyTTL = 24 * time.Hour

type idempotencyCachedResponse struct {
	Status int         `json:"status"`
	Body   interface{} `json:"body"`
}

type responseBodyWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (r *responseBodyWriter) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

func Idempotency(rdb *redis.Client, logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only apply to POST and PUT requests.
		if c.Request.Method != http.MethodPost && c.Request.Method != http.MethodPut {
			c.Next()
			return
		}

		key := c.GetHeader("Idempotency-Key")
		if key == "" {
			c.Next()
			return
		}

		userIDVal, _ := c.Get(UserIDKey)
		redisKey := fmt.Sprintf("idempotency:%v:%s:%s:%s", userIDVal, c.Request.Method, c.FullPath(), key)
		ctx := context.Background()

		// Check if we have a cached response.
		cached, err := rdb.Get(ctx, redisKey).Result()
		if err == nil {
			var resp idempotencyCachedResponse
			if jsonErr := json.Unmarshal([]byte(cached), &resp); jsonErr == nil {
				c.JSON(resp.Status, resp.Body)
				c.Abort()
				return
			}
		}

		// Capture the response.
		blw := &responseBodyWriter{body: bytes.NewBufferString(""), ResponseWriter: c.Writer}
		c.Writer = blw

		c.Next()

		// Store the response in Redis.
		status := c.Writer.Status()
		var body interface{}
		if jsonErr := json.Unmarshal(blw.body.Bytes(), &body); jsonErr != nil {
			body = blw.body.String()
		}

		respToCache := idempotencyCachedResponse{Status: status, Body: body}
		data, err := json.Marshal(respToCache)
		if err != nil {
			logger.Warn("idempotency: failed to marshal response", zap.Error(err))
			return
		}

		if err := rdb.Set(ctx, redisKey, data, idempotencyTTL).Err(); err != nil {
			logger.Warn("idempotency: failed to cache response", zap.Error(err))
		}
	}
}

// ReadBody reads request body and restores it so handlers can re-read.
func ReadBody(c *gin.Context) ([]byte, error) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return nil, err
	}
	c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
	return body, nil
}
