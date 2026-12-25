package module

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/v587-zyf/gc/iface"
	"github.com/v587-zyf/gc/log"
	"github.com/v587-zyf/gc/utils"
	"go.uber.org/zap"
)

type ModuleMgr struct {
	mu      sync.RWMutex
	modules map[string]iface.IModule
	order   []string
}

func NewModuleMgr() *ModuleMgr {
	return &ModuleMgr{
		modules: make(map[string]iface.IModule),
	}
}

// Add 注册模块；重复注册或 nil 模块直接 panic（fail-fast）。
func (mm *ModuleMgr) Add(m iface.IModule) {
	if m == nil {
		panic("module: cannot add nil module")
	}
	name := m.Name()
	mm.mu.Lock()
	defer mm.mu.Unlock()
	if mm.modules == nil {
		mm.modules = make(map[string]iface.IModule)
	}
	if _, ok := mm.modules[name]; ok {
		panic(fmt.Errorf("module: duplicate module %q", name))
	}
	mm.modules[name] = m
	mm.order = append(mm.order, name)
}

func (mm *ModuleMgr) Get(name string) iface.IModule {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	if module, ok := mm.modules[name]; ok {
		return module
	}

	log.Warn("module not exists", zap.String("name", name))
	return nil
}

func (mm *ModuleMgr) Del(name string) {
	mm.mu.Lock()
	defer mm.mu.Unlock()
	if _, ok := mm.modules[name]; ok {
		delete(mm.modules, name)
		for i, n := range mm.order {
			if n == name {
				mm.order = append(mm.order[:i], mm.order[i+1:]...)
				break
			}
		}
		log.Info("module deleted", zap.String("name", name))
	} else {
		log.Warn("module not found for deletion", zap.String("name", name))
	}
}

func (mm *ModuleMgr) Length() int {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	return len(mm.modules)
}

func (mm *ModuleMgr) snapshot() []iface.IModule {
	mm.mu.RLock()
	defer mm.mu.RUnlock()
	list := make([]iface.IModule, 0, len(mm.order))
	for _, name := range mm.order {
		list = append(list, mm.modules[name])
	}
	return list
}

func (mm *ModuleMgr) Init(ctx context.Context, opts ...iface.Option) error {
	list := mm.snapshot()
	if len(list) == 0 {
		return fmt.Errorf("no module")
	}

	errs := make([]error, len(list))
	var wg sync.WaitGroup
	wg.Add(len(list))
	for i, m := range list {
		i, m := i, m
		utils.GoSafe("module init", func() {
			defer wg.Done()
			if err := m.Init(ctx, opts...); err != nil {
				log.Error("module init failed", zap.String("name", m.Name()), zap.Error(err))
				errs[i] = fmt.Errorf("module %s init: %w", m.Name(), err)
			}
		})
	}
	wg.Wait()

	return errors.Join(errs...)
}

func (mm *ModuleMgr) Start() error {
	list := mm.snapshot()
	if len(list) == 0 {
		return fmt.Errorf("no module")
	}

	errs := make([]error, len(list))
	var wg sync.WaitGroup
	wg.Add(len(list))
	for i, m := range list {
		i, m := i, m
		utils.GoSafe("module start", func() {
			defer wg.Done()
			if err := m.Start(); err != nil {
				log.Error("module start failed", zap.String("name", m.Name()), zap.Error(err))
				errs[i] = fmt.Errorf("module %s start: %w", m.Name(), err)
			}
		})
	}
	wg.Wait()

	return errors.Join(errs...)
}

func (mm *ModuleMgr) Run() {
	list := mm.snapshot()
	if len(list) == 0 {
		return
	}

	var wg sync.WaitGroup
	wg.Add(len(list))
	for _, m := range list {
		m := m
		utils.GoSafe("module "+m.Name()+" run", func() {
			defer wg.Done()
			m.Run()
		})
	}
	wg.Wait()
}

// Stop 按注册的逆序同步停止模块，单个模块 panic 不影响其余模块。
func (mm *ModuleMgr) Stop() {
	list := mm.snapshot()
	for i := len(list) - 1; i >= 0; i-- {
		m := list[i]
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Error("module stop panic", zap.String("name", m.Name()), zap.Any("panic", r))
				}
			}()
			m.Stop()
		}()
	}
}
