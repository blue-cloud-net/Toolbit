package tools

import (
	"context"

	"github.com/blue-cloud-net/Toolbit/backend/internal/pkicli"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TextView 调用命令行工具生成 OpenSSL 风格文本视图。
//
// 文本视图是**附加产物**：结构化解析结果才是主产出。因此 CLI 不可用
// 或调用失败时，这里返回空串与 `CLI_UNAVAILABLE` 警告，**不**让工具整体失败
// （降级策略见 docs/api/tools/certificates.md 的说明）。
//
// gen 是具体的生成动作（证书 / CSR / CRL / 密钥各有各的命令）。
func TextView(
	ctx context.Context,
	cli *pkicli.CLI,
	gen func(context.Context, *pkicli.CLI) (string, error),
) (string, []toolerr.Warning) {
	if cli == nil {
		return "", []toolerr.Warning{toolerr.NewWarning(toolerr.WarnCLIAvailable, nil)}
	}

	out, err := gen(ctx, cli)
	if err != nil {
		// 失败原因**不回显**：命令行工具的 stderr 可能含材料片段或口令回显。
		return "", []toolerr.Warning{toolerr.NewWarning(toolerr.WarnCLIAvailable, nil)}
	}
	return out, nil
}
