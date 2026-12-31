package connkeeper

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/number571/go-peer/pkg/network"
	"github.com/number571/go-peer/pkg/state"
)

var (
	_ IConnKeeper = &sConnKeeper{}
)

type sConnKeeper struct {
	fState    state.IState
	fNode     network.INode
	fSettings ISettings
}

func NewConnKeeper(pSett ISettings, pNode network.INode) IConnKeeper {
	return &sConnKeeper{
		fState:    state.NewBoolState(),
		fNode:     pNode,
		fSettings: pSett,
	}
}

func (p *sConnKeeper) GetNetworkNode() network.INode {
	return p.fNode
}

func (p *sConnKeeper) GetSettings() ISettings {
	return p.fSettings
}

func (p *sConnKeeper) Run(pCtx context.Context) error {
	if err := p.fState.Enable(nil); err != nil {
		return errors.Join(ErrRunning, err)
	}
	defer func() { _ = p.fState.Disable(nil) }()

	for {
		p.tryConnectToAll(pCtx)
		select {
		case <-pCtx.Done():
			return pCtx.Err()
		case <-time.After(p.fSettings.GetDuration()):
			// next iter
		}
	}
}

func (p *sConnKeeper) tryConnectToAll(pCtx context.Context) {
	connList := p.fSettings.GetConnections()
	mapConns := p.fNode.GetConnections()

	wg := sync.WaitGroup{}
	for _, addr := range connList {
		if _, ok := mapConns[addr]; ok {
			continue
		}
		if pCtx.Err() != nil {
			break
		}

		wg.Add(1)
		go func(addr string) {
			defer wg.Done()
			_ = p.fNode.AddConnection(pCtx, addr)
		}(addr)
	}

	wg.Wait()
}
