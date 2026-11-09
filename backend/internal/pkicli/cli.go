// Package pkicli 调用 Tongsuo 命令行工具生成 OpenSSL 风格文本视图。
//
// # 为什么走 CLI 而不是 Go 封装
//
// 上游 `tongsuo-go` v0.5.0 **没有** `X509_print` / `X509_REQ_print` /
// `X509_CRL_print` / `EVP_PKEY_print` 的封装（上游 master 亦无），
// 因此「与真实 openssl 输出**逐字一致**」只有一条路：调用同一个铜锁实现的
// `openssl` 命令行工具。
//
// 这**不是**为库缺口自研兜底（AGENTS.md §4.15）：CLI 调用的正是 Tongsuo 自身，
// 输出即官方口径。上游缺口已登记于
// docs/upstream/tongsuo-go-issues.md I-23，待其补齐原生封装后本包可整体退役。
//
// # 边界
//
//   - 本包**不** import `tongsuo-go`：它只起子进程，不碰原生句柄，
//     因此不触碰 AGENTS.md §4.1 的双白名单（`cryptosvc` / `pkisvc`）。
//   - 本包**只做文本渲染**：不解析、不校验、不改写材料。语义判定一律留在
//     `pkisvc`，本包只负责「把已解析的材料按 openssl 的体例打印出来」。
//
// # 安全约束（AGENTS.md §4.5 / §4.6）
//
//   - 材料**只经 stdin** 传入（`-in /dev/stdin`），**绝不**落临时文件：
//     私钥一旦落盘就等于泄漏。
//   - 口令**只经 fd 3** 传入（`-passin fd:3`），**绝不**进 argv：
//     argv 在 `ps` 里对同机所有进程可见。
//   - stderr 只用于判定成败，**绝不**回显到响应或日志（可能含口令回显）。
//   - 命令行参数全部是**字面量**，不经 shell，不做任何字符串拼接。
package pkicli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
)

// MaxOutputLen 是子进程标准输出的上限（字节）。
//
// 文本视图是给人看的：超大输出既拖慢响应也不可读，
// 超出即视为异常（见 AGENTS.md §4.6「输出也不应无限膨胀」）。
const MaxOutputLen = 1 << 20

// ErrUnavailable 表示命令行工具不可用。
//
// 调用方据此**降级**（返回空文本 + 警告），而不是让整个工具失败：
// 结构化解析结果与文本视图是两条独立的产出。
var ErrUnavailable = errors.New("pkicli: openssl 命令行工具不可用")

// CLI 是命令行工具的调用器。
//
// bin 是可执行文件的绝对路径；由环境变量 `TOOLBIT_OPENSSL_BIN` 指定。
type CLI struct {
	// bin 是 openssl 可执行文件的路径。
	bin string
}

// New 构造调用器。
//
// bin 为空串时后续调用一律返回 ErrUnavailable：这样
// 「未部署 CLI」与「CLI 调用失败」在上层是同一种降级路径。
func New(bin string) *CLI {
	return &CLI{bin: bin}
}

// Available 报告命令行工具是否可用。
//
// 判定方式是「文件存在且可执行」——不实际起进程，避免每次解析都多一次 fork。
func (c *CLI) Available() bool {
	if c == nil || c.bin == "" {
		return false
	}
	info, err := os.Stat(c.bin)
	if err != nil {
		return false
	}
	return info.Mode().Perm()&0o111 != 0
}

// run 起一次子进程并返回其标准输出。
//
// stdin 是喂给工具的输入；passin 非空时经 fd 3 传入（口令通道）。
// args 是**字面量**参数，不经 shell。
func (c *CLI) run(ctx context.Context, args []string, stdin []byte, passin string) (string, error) {
	if !c.Available() {
		return "", ErrUnavailable
	}

	// 口令走 fd 3：argv 对同机所有进程可见（ps），fd 不然。
	//
	// 参数必须**先**拼好再建命令：exec 在构造时就固化了 argv。
	var passReader *os.File
	var passWriter *os.File
	if passin != "" {
		var err error
		passReader, passWriter, err = os.Pipe()
		if err != nil {
			return "", err
		}
		defer func() { _ = passReader.Close() }()

		// -passin fd:3 指向 ExtraFiles[0]（子进程内的 fd 3）。
		// 传**读端**：子进程要读口令，父进程负责写。
		args = append(args, "-passin", "fd:3")
	}

	cmd := exec.CommandContext(ctx, c.bin, args...)
	cmd.Stdin = bytes.NewReader(stdin)

	if passReader != nil {
		cmd.ExtraFiles = []*os.File{passReader}
		// 同步写入：口令很短，放得进管道缓冲区（64 KiB），不会阻塞。
		if _, err := passWriter.WriteString(passin); err != nil {
			_ = passWriter.Close()
			return "", err
		}
	}

	out, err := c.exec(cmd, passWriter)
	if err != nil {
		return "", err
	}
	return out, nil
}

// exec 跑一次已构造好的命令并返回其标准输出。
//
// passWriter 非 nil 时是口令管道的写端：必须在 Start **之后**关闭，
// 否则子进程可能在拿到 fd 之前就看到 EOF。
func (c *CLI) exec(cmd *exec.Cmd, passWriter *os.File) (string, error) {
	// 限量读取：防止异常输出把内存吃满。
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	// stderr 丢弃但**必须**接管：否则子进程的 stderr 直连父进程的 stderr。
	cmd.Stderr = io.Discard

	if err := cmd.Start(); err != nil {
		if passWriter != nil {
			_ = passWriter.Close()
		}
		return "", err
	}
	// Start 之后关写端：子进程读到 EOF 才算拿到完整口令。
	if passWriter != nil {
		_ = passWriter.Close()
	}

	// 限量读满即停：超出上限的输出没有阅读价值。
	out, err := io.ReadAll(io.LimitReader(stdout, MaxOutputLen+1))
	if err != nil {
		_ = cmd.Wait()
		return "", err
	}
	if len(out) > MaxOutputLen {
		_ = cmd.Wait()
		return "", errors.New("pkicli: 输出超过上限")
	}
	if err := cmd.Wait(); err != nil {
		// stderr **不回显**：它可能含口令回显或材料片段。
		return "", err
	}
	return string(out), nil
}

// CertText 生成证书的 OpenSSL 文本视图（`openssl x509 -text` 体例）。
//
// pem 是证书的 PEM 文本。
func (c *CLI) CertText(ctx context.Context, pem []byte) (string, error) {
	return c.run(ctx, []string{"x509", "-in", "/dev/stdin", "-text", "-noout"}, pem, "")
}

// CSRText 生成证书签名请求的 OpenSSL 文本视图（`openssl req -text` 体例）。
//
// ⚠️ `openssl req -text` 会打印 **challengePassword 的明文**。
// 本函数在返回前**强制脱敏**该值（见 redactChallengePassword）——
// 「口令值绝不回显」是硬约束（AGENTS.md §4.5）。
func (c *CLI) CSRText(ctx context.Context, pem []byte) (string, error) {
	out, err := c.run(ctx, []string{"req", "-in", "/dev/stdin", "-text", "-noout"}, pem, "")
	if err != nil {
		return "", err
	}
	return redactChallengePassword(out), nil
}

// CRLText 生成吊销列表的 OpenSSL 文本视图（`openssl crl -text` 体例）。
//
// pem 是 CRL 的 PEM 文本。
func (c *CLI) CRLText(ctx context.Context, pem []byte) (string, error) {
	return c.run(ctx, []string{"crl", "-in", "/dev/stdin", "-text", "-noout"}, pem, "")
}

// KeyText 生成密钥的 OpenSSL 文本视图（`openssl pkey -text` 体例）。
//
// pem 是密钥的 PEM 文本；public 为真时按公钥（`-pubin`）解析，
// 否则按私钥解析。passin 是加密私钥的口令（经 fd 3 传入）。
//
// 私钥的文本视图**包含私钥材料**（与 `openssl pkey -text` 一致）。
func (c *CLI) KeyText(ctx context.Context, pem []byte, public bool, passin string) (string, error) {
	args := []string{"pkey", "-in", "/dev/stdin", "-text", "-noout"}
	if public {
		args = append(args, "-pubin")
	}
	return c.run(ctx, args, pem, passin)
}

// redactChallengePassword 抹掉 CSR 文本视图里的挑战口令明文。
//
// `openssl req -text` 的输出形如：
//
//	challengePassword        :SuperSecret123
//
// 本函数把冒号后的值替换为固定占位符，**保留整行的其余部分**
// （缩进、属性名、冒号），使脱敏后的文本仍与 openssl 的版式一致。
//
// 匹配大小写不敏感，且要求属性名与冒号之间只有空白：
// 这样 `challengePassword` 出现在别的上下文（如正文描述）时不会被误伤。
func redactChallengePassword(text string) string {
	if text == "" {
		return text
	}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		lines[i] = redactChallengePasswordLine(line)
	}
	return strings.Join(lines, "\n")
}

// redactChallengePasswordLine 脱敏单行里的挑战口令值。
func redactChallengePasswordLine(line string) string {
	const name = "challengepassword"

	idx := indexFold(line, name)
	if idx < 0 {
		return line
	}
	// 属性名之后必须只剩空白与一个冒号，才是「属性名 : 值」的形态。
	rest := line[idx+len(name):]
	trimmed := strings.TrimLeft(rest, " \t")
	if !strings.HasPrefix(trimmed, ":") {
		return line
	}
	colon := idx + len(name) + (len(rest) - len(trimmed))
	// 冒号后若没有值，本来就没有可泄漏的内容。
	if strings.TrimSpace(line[colon+1:]) == "" {
		return line
	}
	return line[:colon+1] + " <redacted>"
}

// indexFold 返回 needle 在 s 中首次出现的位置（大小写不敏感）。
//
// 不存在时返回 -1。实现刻意保持简单：needle 是**固定**的 ASCII 常量，
// 不是用户输入，因此不存在针对它的注入面。
func indexFold(s, needle string) int {
	return strings.Index(strings.ToLower(s), needle)
}
