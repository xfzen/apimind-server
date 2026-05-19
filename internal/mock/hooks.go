package mock

import "context"

type Context struct {
	ProjectData   any
	InterfaceData any
	Request       any
	MockJSON      any
	ResHeader     map[string]any
	HTTPCode      int
	DelayMillis   int
}

type AfterMockHook interface {
	AfterMock(ctx context.Context, mc *Context) error
}

type NoopAfterMockHook struct{}

func (NoopAfterMockHook) AfterMock(ctx context.Context, mc *Context) error {
	return nil
}
