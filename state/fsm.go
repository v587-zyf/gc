package state

import (
	"errors"
	"sync"
	"time"

	"github.com/v587-zyf/gc/iface"
	"github.com/v587-zyf/gc/log"
	"go.uber.org/zap"
)

type Fsm struct {
	mu          sync.Mutex
	curState    iface.IState
	transitions map[iface.StateTrigger]map[iface.IState]iface.IState
	isRun       bool
	sleepTime   int64 // 下一次可执行的毫秒时间戳
}

func NewFsm() *Fsm {
	return &Fsm{
		transitions: make(map[iface.StateTrigger]map[iface.IState]iface.IState),
		isRun:       false,
	}
}

// SetSleepTime 设置延迟 t 毫秒后再允许 Run 执行。
func (f *Fsm) SetSleepTime(t int) {
	f.mu.Lock()
	f.sleepTime = time.Now().UnixMilli() + int64(t)
	f.mu.Unlock()
}

// Start 设置初始状态并启动运行。
// 注意：Enter/Execute/End 等回调在不持锁的情况下执行，回调内可安全重入 FSM。
func (f *Fsm) Start(initState iface.IState) {
	if initState == nil {
		return
	}
	f.mu.Lock()
	f.curState = initState
	f.isRun = true
	f.sleepTime = 0
	f.mu.Unlock()
	initState.Enter()
}

func (f *Fsm) Run() {
	f.mu.Lock()
	if f.curState == nil || !f.isRun {
		f.mu.Unlock()
		return
	}
	if time.Now().UnixMilli() < f.sleepTime {
		f.mu.Unlock()
		return
	}
	curState := f.curState
	f.mu.Unlock()

	curState.ExecuteBefore()
	curState.Execute()
	curState.ExecuteAfter()
}

func (f *Fsm) Stop() {
	f.mu.Lock()
	f.isRun = false
	curState := f.curState
	f.mu.Unlock()
	if curState != nil {
		curState.End()
	}
}

func (f *Fsm) Pause() {
	f.mu.Lock()
	f.isRun = false
	f.mu.Unlock()
}

func (f *Fsm) Recover() {
	f.mu.Lock()
	f.isRun = true
	f.mu.Unlock()
}

func (f *Fsm) GetRunState() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.isRun
}

func (f *Fsm) Register(trigger iface.StateTrigger, fromStates []iface.IState, toState iface.IState) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if fromStates == nil || toState == nil {
		return
	}
	stateMap, ok := f.transitions[trigger]
	if !ok {
		stateMap = make(map[iface.IState]iface.IState)
		f.transitions[trigger] = stateMap
	}
	for _, fromState := range fromStates {
		if fromState == nil {
			continue
		}
		stateMap[fromState] = toState
	}
}

func (f *Fsm) SetInitState(state iface.IState) {
	f.mu.Lock()
	f.curState = state
	f.mu.Unlock()
}

func (f *Fsm) Event(trigger iface.StateTrigger) error {
	f.mu.Lock()
	if f.curState == nil {
		f.mu.Unlock()
		return errors.New("fsm not started")
	}
	stateMap, ok := f.transitions[trigger]
	if !ok {
		f.mu.Unlock()
		return errors.New("no state switch found")
	}
	state, ok := stateMap[f.curState]
	if !ok {
		f.mu.Unlock()
		return errors.New("no state switch found")
	}
	prev := f.curState
	f.curState = state
	f.mu.Unlock()

	prev.End()
	// End 回调中可能再次调用 Event 切换状态，此时不要再对旧的目标状态调用 Enter。
	f.mu.Lock()
	stillCurrent := f.curState == state
	f.mu.Unlock()
	if stillCurrent {
		state.Enter()
	}
	return nil
}

func (f *Fsm) Debug() {
	f.mu.Lock()
	defer f.mu.Unlock()
	log.Debug("fsm", zap.Bool("isRun", f.isRun), zap.Bool("curState", f.curState != nil), zap.Bool("time", time.Now().UnixMilli() >= f.sleepTime))
}
