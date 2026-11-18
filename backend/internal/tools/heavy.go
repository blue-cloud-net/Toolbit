package tools

import (
	"context"

	"github.com/blue-cloud-net/Toolbit/backend/internal/cryptosvc"
)

// AcquireHeavy 申请一个**重操作**许可。
//
// 重操作（密钥生成、证书与 CRL 签发、PKCS#12 打包等）会长时间占用
// 原生库，全局并发上限为 2（见 docs/standards/03-crypto.md §12）。
//
// 返回的释放函数**必须**被调用（通常用 defer）。
// 申请会**响应 ctx 取消**：排队期间请求被取消时立刻返回 TIMEOUT，
// 不会占着位置空等。
//
// 上下文里没有 Session 时（例如直接调用 handler 的单元测试）
// 返回空操作函数：调用方无需判空。
//
// ⚠️ 同一请求内**不要**重复获取：嵌套调用应由最外层获取一次。
func AcquireHeavy(ctx context.Context, operation string) (func(), error) {
	session := cryptosvc.FromContext(ctx)
	if session == nil {
		return func() {}, nil
	}
	if err := session.Acquire(ctx); err != nil {
		return nil, err
	}
	return func() { session.Release(operation) }, nil
}
