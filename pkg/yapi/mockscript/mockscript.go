package mockscript

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dop251/goja"
)

type SandboxConfig struct {
	Enabled bool
	Timeout time.Duration
}

type Runner struct {
	Config SandboxConfig
}

type Result struct {
	Context map[string]any
}

func NewRunner(cfg SandboxConfig) *Runner {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 2 * time.Second
	}
	return &Runner{Config: cfg}
}

func New(enabled bool, timeout time.Duration) Runner {
	return *NewRunner(SandboxConfig{Enabled: enabled, Timeout: timeout})
}

func Run(ctx context.Context, cfg SandboxConfig, vars map[string]any, script string) (map[string]any, error) {
	return NewRunner(cfg).Run(ctx, vars, script)
}

func (r *Runner) Run(ctx context.Context, vars map[string]any, script string) (map[string]any, error) {
	result, err := r.RunResult(ctx, vars, script)
	if err != nil {
		return nil, err
	}
	return result.Context, nil
}

func (r *Runner) RunResult(runCtx context.Context, vars map[string]any, script string) (Result, error) {
	if runCtx == nil {
		runCtx = context.Background()
	}
	ctx := clone(vars)
	if !r.Config.Enabled || strings.TrimSpace(script) == "" {
		return Result{Context: ctx}, nil
	}

	vm := goja.New()
	if err := installSandbox(vm); err != nil {
		return Result{}, err
	}
	if err := vm.Set("context", ctx); err != nil {
		return Result{}, err
	}

	errCh := make(chan error, 1)
	go func() {
		_, err := vm.RunString(script)
		errCh <- err
	}()

	timeout := r.Config.Timeout
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case err := <-errCh:
		if err != nil {
			return Result{}, err
		}
	case <-runCtx.Done():
		vm.Interrupt(runCtx.Err())
		<-errCh
		return Result{}, runCtx.Err()
	case <-timer.C:
		vm.Interrupt("timeout")
		<-errCh
		return Result{}, errors.New("mockscript: execution timeout")
	}

	exported, ok := vm.Get("context").Export().(map[string]any)
	if !ok {
		return Result{}, errors.New("mockscript: context is not an object")
	}
	return Result{Context: exported}, nil
}

func installSandbox(vm *goja.Runtime) error {
	blocked := func(name string) func(goja.FunctionCall) goja.Value {
		return func(goja.FunctionCall) goja.Value {
			panic(vm.ToValue(fmt.Sprintf("%s is disabled", name)))
		}
	}
	for _, name := range []string{"require", "fetch", "XMLHttpRequest", "eval", "Function"} {
		if err := vm.Set(name, blocked(name)); err != nil {
			return err
		}
	}
	if err := vm.Set("process", nil); err != nil {
		return err
	}
	return vm.Set("setTimeout", func(call goja.FunctionCall) goja.Value {
		if len(call.Arguments) == 0 {
			return goja.Undefined()
		}
		fn, ok := goja.AssertFunction(call.Arguments[0])
		if !ok {
			return goja.Undefined()
		}
		delay := int64(0)
		if len(call.Arguments) > 1 {
			delay = call.Arguments[1].ToInteger()
		}
		if delay > 0 {
			time.Sleep(time.Duration(delay) * time.Millisecond)
		}
		_, _ = fn(goja.Undefined())
		return goja.Undefined()
	})
}

func clone(in map[string]any) map[string]any {
	out := make(map[string]any, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
