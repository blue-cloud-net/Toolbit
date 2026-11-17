package cryptosvc

import (
	"context"

	tsrand "github.com/blue-cloud-net/tongsuo-go/rand"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// RandomBytes 返回 n 个密码学安全随机字节。
//
// 随机源是 Tongsuo 的 RAND_bytes（CSPRNG）。
// 严禁改用 math/rand（见 docs/standards/03-crypto.md §14）。
//
// n 为 0 时返回空切片；n 为负时返回 INVALID_FIELD。
func RandomBytes(n int) ([]byte, error) {
	if n < 0 {
		return nil, toolerr.Newf(toolerr.CodeInvalidField, map[string]any{
			"field":    "length",
			"expected": "non-negative",
		})
	}
	b, err := tsrand.Bytes(n)
	if err != nil {
		return nil, MapError(err)
	}
	return b, nil
}

// RandomIndex 返回 [0, n) 内的**均匀**随机下标。
//
// 用**拒绝采样**消除模偏差：取 4 字节随机数当作 [0, 2^32) 的均匀样本，
// 只接受落在「2^32 的 n 的最大倍数」以内的取值，其余丢弃重取。
//
// 因此**任意** n 都可用（含 n > 256）：不会像「取 1 字节再取模」那样
// 在 n 超过字节范围时退化成死循环。
//
// ctx 为 nil 时按 context.Background() 处理；取消时返回 ctx 的错误。
// n <= 0 返回 INVALID_FIELD；n == 1 直接返回 0。
func RandomIndex(ctx context.Context, n int) (int, error) {
	if n <= 0 {
		return 0, toolerr.Newf(toolerr.CodeInvalidField, map[string]any{
			"field":    "n",
			"expected": "positive",
		})
	}
	if n == 1 {
		return 0, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}

	const space = uint64(1) << 32
	// limit 是 2^32 以内最大的 n 的倍数：落在 [0, limit) 的样本才可用。
	limit := space - (space % uint64(n))
	for {
		if err := ctx.Err(); err != nil {
			return 0, toolerr.Wrap(toolerr.CodeTimeout, err)
		}
		raw, err := RandomBytes(4)
		if err != nil {
			return 0, err
		}
		v := uint64(raw[0])<<24 | uint64(raw[1])<<16 | uint64(raw[2])<<8 | uint64(raw[3])
		if v < limit {
			return int(v % uint64(n)), nil
		}
	}
}
