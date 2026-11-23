package encoding

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestGZipDeflateZstdRoundTrip(t *testing.T) {
	payload := strings.Repeat("toolbit zstd ", 512)

	compressed, err := GZipDeflate(context.Background(), &GZipDeflateRequest{
		Operation: GZipCompress,
		Format:    GZipFormatZstd,
		Input:     ByteInput{Data: payload, Encoding: EncodingUTF8},
	})
	if err != nil {
		t.Fatalf("压缩失败: %v", err)
	}
	comp := compressed.Data.(GZipDeflateResult)

	decompressed, err := GZipDeflate(context.Background(), &GZipDeflateRequest{
		Operation:      GZipDecompress,
		Format:         GZipFormatZstd,
		Input:          ByteInput{Data: comp.Output, Encoding: "base64"},
		OutputEncoding: EncodingUTF8,
	})
	if err != nil {
		t.Fatalf("解压失败: %v", err)
	}
	out := decompressed.Data.(GZipDeflateResult)
	if out.Output != payload {
		t.Fatalf("往返结果不一致：得到 %d 字节，期望 %d", len(out.Output), len(payload))
	}
}

func TestGZipDeflateBrotliRoundTrip(t *testing.T) {
	payload := strings.Repeat("toolbit brotli ", 512)

	compressed, err := GZipDeflate(context.Background(), &GZipDeflateRequest{
		Operation: GZipCompress,
		Format:    GZipFormatBrotli,
		Input:     ByteInput{Data: payload, Encoding: EncodingUTF8},
	})
	if err != nil {
		t.Fatalf("压缩失败: %v", err)
	}
	comp := compressed.Data.(GZipDeflateResult)

	decompressed, err := GZipDeflate(context.Background(), &GZipDeflateRequest{
		Operation:      GZipDecompress,
		Format:         GZipFormatBrotli,
		Input:          ByteInput{Data: comp.Output, Encoding: "base64"},
		OutputEncoding: EncodingUTF8,
	})
	if err != nil {
		t.Fatalf("解压失败: %v", err)
	}
	out := decompressed.Data.(GZipDeflateResult)
	if out.Output != payload {
		t.Fatalf("往返结果不一致：得到 %d 字节，期望 %d", len(out.Output), len(payload))
	}
}

func TestGZipDeflateZstdCompressesRepeatedData(t *testing.T) {
	payload := strings.Repeat("toolbit ", 1024)
	compressed, err := GZipDeflate(context.Background(), &GZipDeflateRequest{
		Operation: GZipCompress,
		Format:    GZipFormatZstd,
		Input:     ByteInput{Data: payload, Encoding: EncodingUTF8},
	})
	if err != nil {
		t.Fatalf("压缩失败: %v", err)
	}
	comp := compressed.Data.(GZipDeflateResult)
	if comp.Ratio >= 1 {
		t.Fatalf("压缩比 = %v，期望小于 1", comp.Ratio)
	}
}

func TestGZipDeflateRejectsZstdLevelOutOfRange(t *testing.T) {
	level := 30
	_, err := GZipDeflate(context.Background(), &GZipDeflateRequest{
		Operation: GZipCompress,
		Format:    GZipFormatZstd,
		Level:     &level,
		Input:     ByteInput{Data: "x", Encoding: EncodingUTF8},
	})
	if err == nil {
		t.Fatal("期望级别校验失败")
	}
}

func TestGZipDeflateRejectsBrotliLevelOutOfRange(t *testing.T) {
	level := 20
	_, err := GZipDeflate(context.Background(), &GZipDeflateRequest{
		Operation: GZipCompress,
		Format:    GZipFormatBrotli,
		Level:     &level,
		Input:     ByteInput{Data: "x", Encoding: EncodingUTF8},
	})
	if err == nil {
		t.Fatal("期望级别校验失败")
	}
}

func TestGZipDeflateRejectsCorruptZstdStream(t *testing.T) {
	_, err := GZipDeflate(context.Background(), &GZipDeflateRequest{
		Operation: GZipDecompress,
		Format:    GZipFormatZstd,
		Input:     ByteInput{Data: string(bytes.Repeat([]byte{0x01}, 32)), Encoding: "base64"},
	})
	if err == nil {
		t.Fatal("期望损坏流报错")
	}
}

func TestGZipDeflateRejectsCorruptBrotliStream(t *testing.T) {
	_, err := GZipDeflate(context.Background(), &GZipDeflateRequest{
		Operation: GZipDecompress,
		Format:    GZipFormatBrotli,
		Input:     ByteInput{Data: string(bytes.Repeat([]byte{0x01}, 32)), Encoding: "base64"},
	})
	if err == nil {
		t.Fatal("期望损坏流报错")
	}
}

func TestGZipDeflateRejectsUnknownFormat(t *testing.T) {
	_, err := GZipDeflate(context.Background(), &GZipDeflateRequest{
		Operation: GZipCompress,
		Format:    "lzma",
		Input:     ByteInput{Data: "x", Encoding: EncodingUTF8},
	})
	if err == nil {
		t.Fatal("期望未知格式被拒绝")
	}
}
