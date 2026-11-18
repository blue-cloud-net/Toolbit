package data

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"hash/crc32"
	"strings"
	"sync"
	"testing"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// TestSnowflakeBatchIsUnique 覆盖「雪花 ID 每次随机选择序列号造成同毫秒重复」：
// 批量生成不得出现重复。
func TestSnowflakeBatchIsUnique(t *testing.T) {
	result, err := IDGenerator(context.Background(), &IDGeneratorRequest{
		Format: IDFormatSnowflake,
		Count:  1000,
	})
	if err != nil {
		t.Fatalf("雪花 ID 生成失败：%v", err)
	}
	ids := result.Data.(IDGeneratorResult).IDs
	if len(ids) != 1000 {
		t.Fatalf("ID 数 = %d，期望 1000", len(ids))
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			t.Fatalf("出现重复的雪花 ID：%s", id)
		}
		seen[id] = true
	}
}

// TestSnowflakeConcurrentIsUnique 覆盖并发场景：同一节点号的序列号必须共享。
func TestSnowflakeConcurrentIsUnique(t *testing.T) {
	const workers = 8
	const perWorker = 200

	var (
		mu   sync.Mutex
		all  []string
		wg   sync.WaitGroup
		fail error
	)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := IDGenerator(context.Background(), &IDGeneratorRequest{
				Format: IDFormatSnowflake,
				Count:  perWorker,
			})
			if err != nil {
				mu.Lock()
				fail = err
				mu.Unlock()
				return
			}
			ids := result.Data.(IDGeneratorResult).IDs
			mu.Lock()
			all = append(all, ids...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	if fail != nil {
		t.Fatalf("并发生成失败：%v", fail)
	}

	seen := make(map[string]bool, len(all))
	for _, id := range all {
		if seen[id] {
			t.Fatalf("并发生成出现重复的雪花 ID：%s", id)
		}
		seen[id] = true
	}
}

// TestSnowflakeSequenceIsMonotonic 覆盖「同一毫秒内序列号递增」：
// 同批生成的 ID 必须单调递增。
func TestSnowflakeSequenceIsMonotonic(t *testing.T) {
	result, err := IDGenerator(context.Background(), &IDGeneratorRequest{
		Format: IDFormatSnowflake,
		Count:  100,
	})
	if err != nil {
		t.Fatalf("雪花 ID 生成失败：%v", err)
	}
	ids := result.Data.(IDGeneratorResult).IDs
	for i := 1; i < len(ids); i++ {
		if ids[i] <= ids[i-1] {
			t.Fatalf("雪花 ID 非递增：%s 之后是 %s", ids[i-1], ids[i])
		}
	}
}

// TestJSONToTypesRustHasNoDuplicateRoot 覆盖「Rust 类型输出重复声明 Root」：
// 根结构与根别名不能同名重复声明。
func TestJSONToTypesRustHasNoDuplicateRoot(t *testing.T) {
	out := generateTypes(t, `{"name":"x","items":[1,2]}`, LangRust)
	if strings.Contains(out, "pub type Root = Root;") {
		t.Errorf("Rust 输出重复声明了 Root：\n%s", out)
	}
	if !strings.Contains(out, "pub struct Root {") {
		t.Errorf("Rust 输出缺少根结构：\n%s", out)
	}
	// 数组别名必须映射到 Rust 的元素类型，不能是 `Vec<number>`。
	if strings.Contains(out, "Vec<number>") {
		t.Errorf("Rust 数组别名未映射元素类型：\n%s", out)
	}
	if !strings.Contains(out, "Vec<f64>") {
		t.Errorf("Rust 数组别名缺少 Vec<f64>：\n%s", out)
	}
}

// TestJSONToTypesJavaKeepsElementType 覆盖「Java 数组别名输出空 class 丢失元素类型」。
func TestJSONToTypesJavaKeepsElementType(t *testing.T) {
	out := generateTypes(t, `{"items":[1,2]}`, LangJava)
	if strings.Contains(out, "public class RootItems {}") {
		t.Errorf("Java 数组别名丢失了元素类型：\n%s", out)
	}
	if !strings.Contains(out, "extends ArrayList<Double>") {
		t.Errorf("Java 数组别名缺少元素类型：\n%s", out)
	}
	if !strings.Contains(out, "import java.util.ArrayList;") {
		t.Errorf("Java 输出缺少 ArrayList 导入：\n%s", out)
	}
}

// TestJSONToTypesGoKeepsElementType 覆盖 Go 的数组别名同样要映射元素类型。
func TestJSONToTypesGoKeepsElementType(t *testing.T) {
	out := generateTypes(t, `{"items":[1,2]}`, LangGo)
	if !strings.Contains(out, "[]float64") {
		t.Errorf("Go 数组别名未映射元素类型：\n%s", out)
	}
	if strings.Contains(out, "[]number") {
		t.Errorf("Go 数组别名含未映射类型：\n%s", out)
	}
}

// TestJSONToTypesTypeScriptKeepsElementType 覆盖 TS 的数组别名。
func TestJSONToTypesTypeScriptKeepsElementType(t *testing.T) {
	out := generateTypes(t, `{"items":[1,2]}`, LangTypeScript)
	if !strings.Contains(out, "number[]") {
		t.Errorf("TS 数组别名未映射元素类型：\n%s", out)
	}
}

// generateTypes 生成指定语言的类型定义文本。
func generateTypes(t *testing.T, input, language string) string {
	t.Helper()
	result, err := JSONToTypes(context.Background(), &JSONToTypesRequest{
		Input:    input,
		Language: language,
	})
	if err != nil {
		t.Fatalf("生成 %s 类型失败：%v", language, err)
	}
	return result.Data.(JSONToTypesResult).Output
}

// TestQRCodeRejectsPixelBombBeforeDecode 覆盖「二维码图片在尺寸校验前已完整解码分配」：
// 压缩体很小但声明尺寸极大的图片必须在完整解码前被拒绝。
func TestQRCodeRejectsPixelBombBeforeDecode(t *testing.T) {
	// 手工构造一个只含 IHDR 的 PNG：声明 50000 × 50000 像素。
	bomb := tinyPNGHeader(50000, 50000)

	_, err := QRCode(context.Background(), &QRCodeRequest{
		Operation:   QROpDecode,
		ImageBase64: base64.StdEncoding.EncodeToString(bomb),
	})
	if err == nil {
		t.Fatal("超大尺寸的 PNG 应被拒绝")
	}
	assertCode(t, err, toolerr.CodeTooLarge)
}

// TestQRCodeAcceptsNormalImage 覆盖正常图片仍可识别：尺寸预检不能误伤。
func TestQRCodeAcceptsNormalImage(t *testing.T) {
	gen, err := QRCode(context.Background(), &QRCodeRequest{
		Operation: QROpGenerate,
		Text:      "toolbit",
	})
	if err != nil {
		t.Fatalf("二维码生成失败：%v", err)
	}
	decoded, err := QRCode(context.Background(), &QRCodeRequest{
		Operation:   QROpDecode,
		ImageBase64: gen.PNGBase64,
	})
	if err != nil {
		t.Fatalf("二维码识别失败：%v", err)
	}
	if decoded.Content != "toolbit" {
		t.Errorf("识别内容 = %q，期望 %q", decoded.Content, "toolbit")
	}
}

// tinyPNGHeader 构造一个只含 IHDR 的 PNG 头。
//
// 用来模拟「像素炸弹」：文件极小，但声明的像素尺寸极大。
func tinyPNGHeader(width, height uint32) []byte {
	// PNG 签名。
	out := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}

	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], width)
	binary.BigEndian.PutUint32(ihdr[4:8], height)
	ihdr[8] = 8  // 位深
	ihdr[9] = 0  // 灰度
	ihdr[10] = 0 // 压缩方式
	ihdr[11] = 0 // 过滤方式
	ihdr[12] = 0 // 非隔行

	chunk := make([]byte, 0, 4+4+len(ihdr)+4)
	length := make([]byte, 4)
	binary.BigEndian.PutUint32(length, uint32(len(ihdr)))
	chunk = append(chunk, length...)
	chunk = append(chunk, []byte("IHDR")...)
	chunk = append(chunk, ihdr...)

	crc := make([]byte, 4)
	binary.BigEndian.PutUint32(crc, crc32.ChecksumIEEE(chunk[4:]))
	chunk = append(chunk, crc...)

	return append(out, chunk...)
}
