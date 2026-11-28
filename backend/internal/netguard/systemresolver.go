package netguard

import (
	"context"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

// DialSystemResolver 与**系统解析器**建立连接。
//
// # 与 DialContext 的区别
//
// 系统解析器来自宿主机的 `/etc/resolv.conf`，属于**运维配置**而非用户输入，
// 因此这条通道**不做**私网 / 环回校验：容器与桌面环境里系统解析器常常就是
// 回环上的桩解析器（Docker 内嵌 DNS 为 `127.0.0.11`），走通用路径会被
// 判成 SSRF 而让 DNS 类工具全部不可用。
//
// 仍然生效的约束：
//
//   - 出网总开关关闭时一律拒绝（ErrDisabled）；
//   - 端口必须在白名单内（与 DialContext 共用 g.allowPort 这一套）；
//   - 主机必须是 **IP 字面量**：**不做** DNS 解析。
//
// 最后一条是这条通道的安全边界：系统解析器地址本来就是 IP，
// 一旦允许解析，旁路就退化成了「任意主机名都能连」的通道。
//
// # 使用约束
//
// **只允许**用于系统解析器。用户显式输入的解析器地址必须走 DialContext
// （解析 → 私网校验 → 钉 IP），否则 SSRF 防护形同虚设。
func (g *Guard) DialSystemResolver(ctx context.Context, network, address string) (net.Conn, error) {
	if err := g.requireEnabled(); err != nil {
		return nil, err
	}
	host, port, err := g.hostPort(address)
	if err != nil {
		return nil, err
	}
	addr, err := netip.ParseAddr(strings.Trim(host, "[]"))
	if err != nil {
		// 主机名一律拒绝：这条通道只接受 IP 字面量。
		return nil, &Error{Reason: ReasonHost}
	}
	return g.dialer.DialContext(ctx, network, net.JoinHostPort(addr.Unmap().String(), strconv.Itoa(port)))
}
