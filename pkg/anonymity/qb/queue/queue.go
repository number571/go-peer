package queue

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/number571/go-peer/pkg/crypto/hashing"
	"github.com/number571/go-peer/pkg/crypto/random"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer1"
	"github.com/number571/go-peer/pkg/crypto/scheme/layer2"
	"github.com/number571/go-peer/pkg/encoding"
	"github.com/number571/go-peer/pkg/state"
)

var (
	_ IQBProblemProcessor = &sQBProblemProcessor{}
)

type sQBProblemProcessor struct {
	fState state.IState

	fSettings ISettings
	fScheme   layer2.IScheme

	fMainPool *sMainPool
	fRandPool *sRandPool
}

type sMainPool struct {
	fMutex     sync.Mutex
	fCount     int64 // atomic variable
	fQueue     chan layer1.IMessage
	fRawQueue  map[uint64]chan []byte
	fConsumers map[string]uint64
}

type sRandPool struct {
	fCount                 int64 // atomic variable
	fQueue                 chan layer1.IMessage
	fReceiver              layer2.IParticipantKey
	fIterOfSwitchRandomKey uint64
}

func NewQBProblemProcessor(pSettings ISettings, pScheme layer2.IScheme) IQBProblemProcessor {
	consumersCap := pSettings.GetConsumersCap()
	queuePoolCap := pSettings.GetQueuePoolCap()
	return &sQBProblemProcessor{
		fState:    state.NewBoolState(),
		fSettings: pSettings,
		fScheme:   pScheme,
		fMainPool: &sMainPool{
			fQueue:     make(chan layer1.IMessage, queuePoolCap[0]*consumersCap),
			fConsumers: make(map[string]uint64, 128),
			fRawQueue: func() map[uint64]chan []byte {
				m := make(map[uint64]chan []byte, consumersCap)
				for i := uint64(0); i < consumersCap; i++ {
					m[i] = make(chan []byte, queuePoolCap[0])
				}
				return m
			}(),
		},
		fRandPool: &sRandPool{
			fQueue:    make(chan layer1.IMessage, queuePoolCap[1]),
			fReceiver: pScheme.GetRandomKey(),
		},
	}
}

func (p *sQBProblemProcessor) GetSettings() ISettings {
	return p.fSettings
}

func (p *sQBProblemProcessor) GetScheme() layer2.IScheme {
	return p.fScheme
}

func (p *sQBProblemProcessor) Run(pCtx context.Context) error {
	ctx, cancel := context.WithCancel(pCtx)
	defer cancel()

	if err := p.fState.Enable(nil); err != nil {
		return errors.Join(ErrRunning, err)
	}
	defer func() { _ = p.fState.Disable(nil) }()

	wg := sync.WaitGroup{}
	wg.Add(2)

	go p.runRandPoolFiller(ctx, cancel, &wg)
	go p.runMainPoolFiller(ctx, cancel, &wg)

	wg.Wait()
	return ctx.Err()
}

func (p *sQBProblemProcessor) runRandPoolFiller(pCtx context.Context, pCancel func(), pWG *sync.WaitGroup) {
	defer func() {
		pWG.Done()
		pCancel()
	}()
	for {
		select {
		case <-pCtx.Done():
			return
		default:
			if err := p.fillRandPool(pCtx); err != nil {
				return
			}
		}
	}
}

func (p *sQBProblemProcessor) runMainPoolFiller(pCtx context.Context, pCancel func(), pWG *sync.WaitGroup) {
	defer func() {
		pWG.Done()
		pCancel()
	}()

	ticker := time.NewTicker(p.fSettings.GetQueuePeriod())
	defer ticker.Stop()

	for i := uint64(0); ; i = (i + 1) % p.fSettings.GetConsumersCap() {
		select {
		case <-pCtx.Done():
			return
		case <-ticker.C:
			// next queue
			continue
		case msg := <-p.fMainPool.fRawQueue[i]:
			if err := p.pushMessage(pCtx, p.fMainPool.fQueue, msg); err != nil {
				atomic.AddInt64(&p.fMainPool.fCount, -1)
				return
			}
		}
	}
}

func (p *sQBProblemProcessor) EnqueueMessage(pKey layer2.IParticipantKey, pBytes []byte) error {
	incCount := atomic.AddInt64(&p.fMainPool.fCount, 1)
	if uint64(incCount) > uint64(cap(p.fMainPool.fQueue)) { //nolint:gosec
		atomic.AddInt64(&p.fMainPool.fCount, -1)
		return ErrQueueLimit
	}

	rawMsg, err := p.fScheme.EncryptMessage(pKey, pBytes)
	if err != nil {
		atomic.AddInt64(&p.fMainPool.fCount, -1)
		return errors.Join(ErrEncryptMessage, err)
	}

	p.fMainPool.fMutex.Lock()
	hash := hashing.NewHasher(pKey.ToBytes()).ToString()
	v, ok := p.fMainPool.fConsumers[hash]
	if !ok {
		v = uint64(len(p.fMainPool.fConsumers)) % p.fSettings.GetConsumersCap()
		p.fMainPool.fConsumers[hash] = v
	}
	p.fMainPool.fMutex.Unlock()

	select {
	case p.fMainPool.fRawQueue[v] <- rawMsg:
		return nil
	default:
		atomic.AddInt64(&p.fMainPool.fCount, -1)
		return ErrQueueLimit
	}
}

func (p *sQBProblemProcessor) DequeueMessage(pCtx context.Context) layer1.IMessage {
	ticker := time.NewTicker(p.fSettings.GetQueuePeriod())
	defer ticker.Stop()

	for {
		select {
		case <-pCtx.Done():
			return nil
		case <-ticker.C:
			select {
			case x := <-p.fMainPool.fQueue:
				// the main queue is checked first
				atomic.AddInt64(&p.fMainPool.fCount, -1)
				return x
			default:
				// take an existing message from any ready queue
				select {
				case <-pCtx.Done():
					return nil
				case x := <-p.fMainPool.fQueue:
					atomic.AddInt64(&p.fMainPool.fCount, -1)
					return x
				case x := <-p.fRandPool.fQueue:
					atomic.AddInt64(&p.fRandPool.fCount, -1)
					return x
				}
			}
		}
	}
}

func (p *sQBProblemProcessor) fillRandPool(pCtx context.Context) error {
	incCount := atomic.AddInt64(&p.fRandPool.fCount, 1)

	if uint64(incCount) > uint64(cap(p.fRandPool.fQueue)) { //nolint:gosec
		timer := time.NewTimer(p.fSettings.GetQueuePeriod() / 2)
		defer timer.Stop()

		atomic.AddInt64(&p.fRandPool.fCount, -1)
		select {
		case <-pCtx.Done():
			return pCtx.Err()
		case <-timer.C:
			return nil
		}
	}

	// update pseudo-receiver's key
	if p.fRandPool.fIterOfSwitchRandomKey >= p.fSettings.GetSwitchRandomKeyAfterIter() {
		p.fRandPool.fReceiver = p.fScheme.GetRandomKey()
		p.fRandPool.fIterOfSwitchRandomKey = 0
	}
	p.fRandPool.fIterOfSwitchRandomKey++

	msg, err := p.fScheme.EncryptMessage(
		p.fRandPool.fReceiver,
		random.NewRandom().GetBytes(encoding.CSizeUint64),
	)
	if err != nil {
		panic(err)
	}

	if err := p.pushMessage(pCtx, p.fRandPool.fQueue, msg); err != nil {
		atomic.AddInt64(&p.fRandPool.fCount, -1)
		return err
	}

	return nil
}

func (p *sQBProblemProcessor) pushMessage(pCtx context.Context, pQueue chan<- layer1.IMessage, pMsg []byte) error {
	chNetMsg := make(chan layer1.IMessage, 1)
	go func() {
		chNetMsg <- layer1.NewMessage(
			p.fSettings.GetMessageConstructSettings(),
			pMsg,
		)
	}()
	select {
	case <-pCtx.Done():
		return pCtx.Err()
	case netMsg := <-chNetMsg:
		select {
		case <-pCtx.Done():
			return pCtx.Err()
		case pQueue <- netMsg:
			return nil
		}
	}
}
