package httpx

import (
	"io"

	"github.com/gin-gonic/gin"
)

// bodyCounterKey 是字节计数器在 gin 上下文中的键。
const bodyCounterKey = "toolbit.requestBodyCounter"

// countingReader 统计从请求体读取的字节数。
type countingReader struct {
	r io.ReadCloser
	n int64
}

// Read 读取并累计字节数。
func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += int64(n)
	return n, err
}

// Close 关闭底层请求体。
func (c *countingReader) Close() error {
	return c.r.Close()
}

// CountBody 给请求体套一层字节计数器。
//
// chunked 传输时 Request.ContentLength 是 -1（长度未知），
// 因此**实测读取字节数**才是可靠口径：它同时适用于定长与分块请求。
//
// 必须在读取请求体**之前**调用；重复调用只生效一次。
func CountBody(c *gin.Context) {
	if c.Request == nil || c.Request.Body == nil {
		return
	}
	if _, ok := c.Request.Body.(*countingReader); ok {
		return
	}
	counter := &countingReader{r: c.Request.Body}
	c.Request.Body = counter
	c.Set(bodyCounterKey, counter)
}

// RequestBytes 返回本次请求**实际读取**的请求体字节数。
//
// 未启用计数器时退回 ContentLength；两者都不可得时返回 0（**不**返回负数）。
func RequestBytes(c *gin.Context) int64 {
	if c == nil {
		return 0
	}
	if v, ok := c.Get(bodyCounterKey); ok {
		if counter, ok := v.(*countingReader); ok {
			return counter.n
		}
	}
	if c.Request != nil && c.Request.ContentLength > 0 {
		return c.Request.ContentLength
	}
	return 0
}

// PayloadSize 返回业务数据载荷的字节数。
//
// 信封里包含 meta 本身，而 meta 又含 outputBytes：
// 响应总长在写出前**无法**得知（会自引用）。
// 因此 outputBytes 记的是**业务数据**的字节数，不含信封。
func PayloadSize(data any) int64 {
	return payloadSize(data)
}
