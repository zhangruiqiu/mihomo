package outboundgroup

import (
	"context"
	"errors"
	"sync/atomic"

	C "github.com/metacubex/mihomo/constant"
)

var capabilityTestSequence atomic.Uint64

type strategyTestProxy struct {
	C.Proxy
	name     string
	alive    bool
	addr     string
	provider string
}

func (p strategyTestProxy) Name() string                { return p.name }
func (p strategyTestProxy) AliveForTestUrl(string) bool { return p.alive }
func (p strategyTestProxy) Addr() string                { return p.addr }
func (p strategyTestProxy) Type() C.AdapterType         { return C.Http }
func (p strategyTestProxy) ProxyInfo() C.ProxyInfo      { return C.ProxyInfo{ProviderName: p.provider} }

func (p strategyTestProxy) StatusTest(context.Context, string) (uint16, bool, error) {
	return 0, false, errors.New("capability probe unavailable in tests")
}

type filterOrderProxy struct {
	C.Proxy
	name string
}

func (p *filterOrderProxy) Name() string                { return p.name }
func (p *filterOrderProxy) AliveForTestUrl(string) bool { return true }
