package pki

import (
	"context"
	"testing"
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/cryptosvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/pkisvc"
	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// heavyConcurrency 是重操作许可的全局并发上限。
const heavyConcurrency = 2

// heavyRequest 返回一个合法的自签证书请求。
func heavyRequest() *CertGenRequest {
	return &CertGenRequest{
		SignMode:         pkisvc.SignModeSelf,
		Subject:          SubjectInput{CN: "gate.unit.example.com"},
		Key:              KeyGenInput{Type: "EC", Curve: "P-256"},
		NotAfterDays:     30,
		BasicConstraints: &BasicConstraintsInput{IsCA: true, PathLen: 1},
	}
}

// TestCertGenRespectsHeavyLimit 覆盖「证书签发未进入全局并发闸门」：
// 重操作必须占用 Session 的许可，排队时能被取消。
func TestCertGenRespectsHeavyLimit(t *testing.T) {
	session := cryptosvc.NewSession(context.Background())
	ctx := session.Context()

	// 占满全部重操作许可。
	for i := 0; i < heavyConcurrency; i++ {
		if err := session.Acquire(ctx); err != nil {
			t.Fatalf("第 %d 次 Acquire 失败：%v", i, err)
		}
	}

	// 取消上下文：正在排队的重操作必须立刻返回，而不是无限等待。
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()

	done := make(chan error, 1)
	go func() {
		_, err := CertGen(cancelCtx, heavyRequest())
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("许可耗尽时 CertGen 应失败")
		}
		toolErr, ok := err.(*toolerr.Error)
		if !ok {
			t.Fatalf("期望 *toolerr.Error，实际 %T", err)
		}
		if toolErr.Code != toolerr.CodeTimeout {
			t.Errorf("错误码 = %s，期望 %s", toolErr.Code, toolerr.CodeTimeout)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("CertGen 没有响应 ctx 取消")
	}

	for i := 0; i < heavyConcurrency; i++ {
		session.Release("test")
	}
}

// TestCSRGenRespectsHeavyLimit 覆盖「CSR 签发未进入全局并发闸门」。
func TestCSRGenRespectsHeavyLimit(t *testing.T) {
	session := cryptosvc.NewSession(context.Background())
	ctx := session.Context()

	for i := 0; i < heavyConcurrency; i++ {
		if err := session.Acquire(ctx); err != nil {
			t.Fatalf("第 %d 次 Acquire 失败：%v", i, err)
		}
	}

	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()

	done := make(chan error, 1)
	go func() {
		_, err := CSRGen(cancelCtx, nil, &CSRGenRequest{
			Subject: SubjectInput{CN: "gate.unit.example.com"},
			Key:     KeyGenInput{Type: "EC", Curve: "P-256"},
		})
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("许可耗尽时 CSRGen 应失败")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("CSRGen 没有响应 ctx 取消")
	}

	for i := 0; i < heavyConcurrency; i++ {
		session.Release("test")
	}
}

// TestPFXPackRespectsHeavyLimit 覆盖「PFX 打包未进入全局并发闸门」。
func TestPFXPackRespectsHeavyLimit(t *testing.T) {
	// 先生成一份证书与私钥（此时许可还没被占满）。
	generated, err := CertGen(context.Background(), heavyRequest())
	if err != nil {
		t.Fatalf("生成证书失败：%v", err)
	}
	pair := generated.Data.(*CertGenResult)

	session := cryptosvc.NewSession(context.Background())
	ctx := session.Context()

	for i := 0; i < heavyConcurrency; i++ {
		if err := session.Acquire(ctx); err != nil {
			t.Fatalf("第 %d 次 Acquire 失败：%v", i, err)
		}
	}

	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()

	done := make(chan error, 1)
	go func() {
		_, err := PFXPack(cancelCtx, &PFXPackRequest{
			Cert:       PemBundle{Data: pair.CertPem, Format: "pem"},
			Key:        KeyInput{Data: pair.PrivateKeyPem, Format: "pem"},
			Passphrase: "gate-pass",
		})
		done <- err
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("许可耗尽时 PFXPack 应失败")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("PFXPack 没有响应 ctx 取消")
	}

	for i := 0; i < heavyConcurrency; i++ {
		session.Release("test")
	}
}
