// Package credentials 实现「凭据」类工具。
//
// 本包的工具围绕**口令与凭据材料**展开：随机材料生成、HTTP Basic 凭据
// 编解码、配置文本中的凭据检查，以及口令的抗猜测强度评估。
//
// 边界：
//   - 随机源一律经 cryptosvc 转调 Tongsuo（AGENTS.md §4.1）；
//   - 编解码只做**表示层**转换，不做密码学运算；
//   - 所有工具都**不保存**输入与结果，也不写入日志（AGENTS.md §4.6）。
package credentials

import (
	"context"

	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// Definitions 返回凭据类工具的实现列表。
//
// 登记是**显式**的：**禁止**用 init() 副作用注册。
func Definitions() []tools.Definition {
	return []tools.Definition{
		{
			Slug: "secret-gen",
			NewRequest: func() tools.Request {
				return &SecretGenRequest{}
			},
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return SecretGen(ctx, req.(*SecretGenRequest))
			},
		},
		{
			Slug: "password-policy",
			NewRequest: func() tools.Request {
				return &PasswordPolicyRequest{}
			},
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return PasswordPolicy(ctx, req.(*PasswordPolicyRequest))
			},
		},
		{
			Slug: "totp",
			NewRequest: func() tools.Request {
				return &TOTPRequest{}
			},
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return TOTP(ctx, req.(*TOTPRequest))
			},
		},
		{
			Slug: "password-strength",
			NewRequest: func() tools.Request {
				return &PasswordStrengthRequest{}
			},
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return PasswordStrength(ctx, req.(*PasswordStrengthRequest))
			},
		},
		{
			Slug: "basic-auth",
			NewRequest: func() tools.Request {
				return &BasicAuthRequest{}
			},
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return BasicAuth(ctx, req.(*BasicAuthRequest))
			},
		},
		{
			Slug: "secret-scan",
			NewRequest: func() tools.Request {
				return &SecretScanRequest{}
			},
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return SecretScan(ctx, req.(*SecretScanRequest))
			},
		},
	}
}
