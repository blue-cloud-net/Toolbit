package credentials

import (
	"math"
	"math/big"
)

// 熵的计算方式。
//
// 它随响应一起返回，让调用方知道这个数**是怎么算出来的**。
const (
	// EntropyMethodCharset 表示熵按**字符池取值空间**计算。
	EntropyMethodCharset = "charset"
	// EntropyMethodPassphrase 表示熵按**单词表取值空间**计算。
	EntropyMethodPassphrase = "passphrase"
	// EntropyMethodBytes 表示熵是**精确值**（字节数 × 8）。
	//
	// 随机字节没有取值空间上的约束，因此不需要保守估计。
	EntropyMethodBytes = "bytes"
)

// estimateCharsetEntropy 返回字符池生成路径的熵（bit）。
//
// 它描述的是**本工具生成的这一类字符串有多少种可能取值**，
// 而不是「任意用户口令的真实熵」。
//
// 未启用「每类至少一个」时，取值空间是 P^L（字符池大小的 L 次幂）。
//
// 启用后，取值空间是「至少含每类一个字符」的字符串数，用**容斥原理**计算：
//
//	N = Σ_{S ⊆ 类集} (-1)^|S| · (|P| − Σ_{i∈S} |C_i|)^L
//
// 由于 N ≤ P^L，受约束时的报告值**低于**未约束的朴素公式，
// 因此这个值对实际生成过程是**保守**的：它不夸大。
//
// 例：两类字符（各 26 个）生成长度 2 的口令时，取值空间只有 1352 种
// （一个字母 + 一个字母的两种顺序），而不是 52² = 2704 种。
//
// 字符池与长度都可能让 P^L 超出 float64 的表示范围，
// 因此中间结果用 big.Int **精确**计算，最后再换算成以 2 为底的对数。
func estimateCharsetEntropy(length int, pool charset, classes []charset, requireEachClass bool) float64 {
	if length <= 0 || len(pool) == 0 {
		return 0
	}
	poolSize := len(pool)
	// 只有一个字符类时，「每类至少一个」恒成立，取值空间仍是 P^L。
	if !requireEachClass || len(classes) <= 1 {
		return float64(length) * math.Log2(float64(poolSize))
	}

	total := new(big.Int)
	base := big.NewInt(int64(length))
	for mask := 0; mask < 1<<len(classes); mask++ {
		excluded := 0
		parity := 0
		for i, class := range classes {
			if mask&(1<<i) == 0 {
				continue
			}
			excluded += len(class)
			parity++
		}
		remaining := poolSize - excluded
		if remaining <= 0 {
			continue
		}
		term := new(big.Int).Exp(big.NewInt(int64(remaining)), base, nil)
		if parity%2 == 1 {
			total.Sub(total, term)
		} else {
			total.Add(total, term)
		}
	}
	if total.Sign() <= 0 {
		return 0
	}
	return log2Big(total)
}

// log2Big 返回大整数 n 的以 2 为底的对数。
//
// n 的位数可能远超 float64 的尾数精度，因此先转成 big.Float，
// 拆成尾数与指数后再求对数，避免溢出与精度塌陷。
func log2Big(n *big.Int) float64 {
	if n.Sign() <= 0 {
		return 0
	}
	f := new(big.Float).SetPrec(128).SetInt(n)
	mant := new(big.Float)
	exp := f.MantExp(mant)
	m, _ := mant.Float64()
	return float64(exp) + math.Log2(m)
}
