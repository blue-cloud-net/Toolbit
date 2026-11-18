package text

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestTextDiffRejectsHugeLineProduct 覆盖「文本差异允许分配约 3.2 GB 的
// 完整 LCS 矩阵」：两侧行数的乘积超预算时必须返回可控错误。
func TestTextDiffRejectsHugeLineProduct(t *testing.T) {
	const lines = 20000
	left := strings.Repeat("a\n", lines)
	right := strings.Repeat("b\n", lines)

	done := make(chan error, 1)
	go func() {
		_, err := TextDiff(context.Background(), &TextDiffRequest{
			Mode:  DiffModeText,
			Left:  DiffInput{Data: left},
			Right: DiffInput{Data: right},
		})
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("行数乘积超预算时文本差异应报错")
		}
		toolErr, ok := err.(*toolerr.Error)
		if !ok {
			t.Fatalf("期望 *toolerr.Error，实际 %T", err)
		}
		if toolErr.Code != toolerr.CodeTooLarge {
			t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeTooLarge)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("文本差异没有在预算内返回")
	}
}

// TestTextDiffSmallInputStaysCorrect 覆盖「小文本保持正确」。
func TestTextDiffSmallInputStaysCorrect(t *testing.T) {
	result, err := TextDiff(context.Background(), &TextDiffRequest{
		Mode:  DiffModeText,
		Left:  DiffInput{Data: "a\nb\nc\n"},
		Right: DiffInput{Data: "a\nx\nc\n"},
	})
	if err != nil {
		t.Fatalf("文本差异失败：%v", err)
	}
	data := result.Data.(TextDiffResult)
	if data.Identical {
		t.Error("Identical = true，期望 false")
	}
	if data.Stat.Added != 1 || data.Stat.Removed != 1 || data.Stat.Unchanged != 2 {
		t.Errorf("统计 = %+v，期望新增 1、删除 1、未变 2", data.Stat)
	}
}

// TestTextDiffRespectsCancellation 覆盖「取消请求停止计算」。
func TestTextDiffRespectsCancellation(t *testing.T) {
	const lines = 2000
	left := strings.Repeat("a\n", lines)
	right := strings.Repeat("b\n", lines)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := TextDiff(ctx, &TextDiffRequest{
		Mode:  DiffModeText,
		Left:  DiffInput{Data: left},
		Right: DiffInput{Data: right},
	})
	if err == nil {
		t.Fatal("已取消的请求应返回错误")
	}
}
