package network

import (
	"context"

	"github.com/blue-cloud-net/Toolbit/backend/internal/netguard"
	"github.com/blue-cloud-net/Toolbit/backend/internal/tools"
)

// Definitions 返回网络类工具的实现。
//
// 全部出网工具都通过**同一个** netguard 守卫建连；守卫为 nil 时
// 所有出网工具都会返回 NETWORK_DISABLED。
//
// 本函数**不**登记以下两个 slug，它们各有专门的处理：
//   - `ssl-check`：只有 WebSocket 流式端点（GET /api/v1/tools/ssl-check/stream）；
//   - `websocket-test`：`transport: client`，没有后端端点。
func Definitions(g *netguard.Guard) []tools.Definition {
	return []tools.Definition{
		{
			Slug:       "cidr-calc",
			NewRequest: func() tools.Request { return &CIDRCalcRequest{} },
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return CIDRCalc(ctx, req.(*CIDRCalcRequest))
			},
		},
		{
			Slug:       "dns-lookup",
			NewRequest: func() tools.Request { return &DNSLookupRequest{} },
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return DNSLookup(ctx, g, req.(*DNSLookupRequest))
			},
		},
		{
			Slug:       "dns-whois",
			NewRequest: func() tools.Request { return &DNSWhoisRequest{} },
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return DNSWhois(ctx, g, req.(*DNSWhoisRequest))
			},
		},
		{
			Slug:       "dnssec-check",
			NewRequest: func() tools.Request { return &DNSSECCheckRequest{} },
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return DNSSECCheck(ctx, g, req.(*DNSSECCheckRequest))
			},
		},
		{
			Slug:       "dns-ptr",
			NewRequest: func() tools.Request { return &DNSPTRRequest{} },
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return DNSPTR(ctx, g, req.(*DNSPTRRequest))
			},
		},
		{
			Slug:       "mail-domain-check",
			NewRequest: func() tools.Request { return &MailDomainCheckRequest{} },
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return MailDomainCheck(ctx, g, req.(*MailDomainCheckRequest))
			},
		},
		{
			// common-ports 是**纯查表**工具：内置端口快照，不出网，
			// 因此不需要 netguard 守卫。
			Slug:       "common-ports",
			NewRequest: func() tools.Request { return &CommonPortRequest{} },
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return CommonPorts(ctx, req.(*CommonPortRequest))
			},
		},
		{
			// dns-servers 是**纯查表**工具：内置目录快照，不出网，
			// 因此不需要 netguard 守卫。
			Slug:       "dns-servers",
			NewRequest: func() tools.Request { return &DNSServersRequest{} },
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return DNSServers(ctx, req.(*DNSServersRequest))
			},
		},
		{
			Slug:       "cert-chain-fetch",
			NewRequest: func() tools.Request { return &ChainFetchRequest{} },
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return ChainFetch(ctx, g, req.(*ChainFetchRequest))
			},
		},
		{
			Slug:       "domain-verify",
			NewRequest: func() tools.Request { return &DomainVerifyRequest{} },
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return DomainVerify(ctx, g, req.(*DomainVerifyRequest))
			},
		},
		{
			Slug:       "ct-search",
			NewRequest: func() tools.Request { return &CTSearchRequest{} },
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return CTSearch(ctx, g, req.(*CTSearchRequest))
			},
		},
		{
			Slug: "ua-header-parse",
			NewRequest: func() tools.Request {
				return &UAParserRequest{}
			},
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return UAParser(ctx, req.(*UAParserRequest))
			},
		},
		{
			Slug: "ua-header-gen",
			NewRequest: func() tools.Request {
				return &HeaderGeneratorRequest{}
			},
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return HeaderGenerator(ctx, req.(*HeaderGeneratorRequest))
			},
		},
		{
			Slug: "mime-lookup",
			NewRequest: func() tools.Request {
				return &MimeLookupRequest{}
			},
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return MimeLookup(ctx, req.(*MimeLookupRequest))
			},
		},
		{
			Slug: "http-status",
			NewRequest: func() tools.Request {
				return &HttpStatusRequest{}
			},
			Handle: func(ctx context.Context, req tools.Request) (tools.Result, error) {
				return HttpStatus(ctx, req.(*HttpStatusRequest))
			},
		},
	}
}
