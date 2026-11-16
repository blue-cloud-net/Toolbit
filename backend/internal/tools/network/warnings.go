package network

import (
	"time"

	"github.com/blue-cloud-net/Toolbit/backend/internal/toolerr"
)

// chainWarnings 依据链的状态给出警告。
//
// 警告只描述**事实**，不改变 HTTP 状态。
//
// chain 是被判定的证书链（通常取第一条链）。
func chainWarnings(chain FetchedChain, host string) []toolerr.Warning {
	warnings := make([]toolerr.Warning, 0, 3)
	cert := chain.Certificate

	if !cert.ChainValid {
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnUntrustedChain, nil))
	} else if !cert.Verified {
		// 链在「链内自洽」意义下通过，但没有系统信任根可用。
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnUntrustedChain, nil))
	}
	if cert.SelfSigned {
		warnings = append(warnings, toolerr.NewWarning(toolerr.WarnSelfSignedCert, nil))
	}

	if cert.NotBefore != "" || cert.NotAfter != "" {
		now := time.Now()
		notBefore, beforeErr := time.Parse(time.RFC3339, cert.NotBefore)
		notAfter, afterErr := time.Parse(time.RFC3339, cert.NotAfter)
		switch {
		case afterErr == nil && now.After(notAfter):
			warnings = append(warnings, toolerr.NewWarning(toolerr.WarnExpiredCert, nil))
		case beforeErr == nil && now.Before(notBefore):
			warnings = append(warnings, toolerr.NewWarning(toolerr.WarnNotYetValid, nil))
		}
	}
	_ = host
	return warnings
}
