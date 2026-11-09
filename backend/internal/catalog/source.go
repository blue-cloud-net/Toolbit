package catalog

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

// SourceKind 表示目录的来源。
type SourceKind string

// 目录来源取值。
const (
	// SourceEmbedded 表示使用编译进二进制的内嵌目录。
	SourceEmbedded SourceKind = "embedded"
	// SourceFile 表示从外部文件装载。
	SourceFile SourceKind = "file"
)

// Snapshot 是一次装载的快照。
//
// 目录在运行期**不可变**：重载时整体替换，
// 因此持有快照的读者永远不会看到「半更新」的状态。
type Snapshot struct {
	// Catalog 是解析后的目录。
	Catalog *Catalog
	// Source 是来源：内嵌或外部文件。
	Source SourceKind
	// Path 是外部文件的路径；内嵌时为空串。
	Path string
	// ModTime 是外部文件的修改时间；内嵌时为零值。
	ModTime time.Time
	// Size 是外部文件的字节数；内嵌时为零。
	Size int64
	// LoadedAt 是本次装载的时刻。
	LoadedAt time.Time
	// Hash 是目录**规范化内容**的短哈希。
	//
	// 对解析后的结构取哈希，而不是对文件字节取哈希：
	// 注释与空白的调整不应改变哈希值，而两份语义相同的配置
	// 无论排版如何都应得到同一个哈希。
	Hash string
}

// LoadEmbedded 装载内嵌目录并返回快照。
func LoadEmbedded() (*Snapshot, error) {
	c, err := Load()
	if err != nil {
		return nil, err
	}
	return &Snapshot{
		Catalog:  c,
		Source:   SourceEmbedded,
		LoadedAt: time.Now(),
		Hash:     hashCatalog(c),
	}, nil
}

// LoadFile 从外部文件装载目录并返回快照。
//
// 文件不可读或内容非法时返回错误，**不**返回半成品快照。
func LoadFile(path string) (*Snapshot, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("读取目录文件失败: %w", err)
	}
	c, err := Parse(data)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(path)
	if err != nil {
		// 读到了内容但拿不到元信息：不影响目录本身，
		// 只是热重载无法比较修改时间。
		return &Snapshot{
			Catalog:  c,
			Source:   SourceFile,
			Path:     path,
			LoadedAt: time.Now(),
			Hash:     hashCatalog(c),
		}, nil
	}
	return &Snapshot{
		Catalog:  c,
		Source:   SourceFile,
		Path:     path,
		ModTime:  info.ModTime(),
		Size:     info.Size(),
		LoadedAt: time.Now(),
		Hash:     hashCatalog(c),
	}, nil
}

// hashCatalog 计算目录规范化内容的短哈希。
//
// 规范化 = 解析后的结构按 JSON 序列化：键序由 Go 的 map 序列化保证稳定，
// 因此同一份语义配置总是得到同一个哈希。
func hashCatalog(c *Catalog) string {
	b, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:8]
}
