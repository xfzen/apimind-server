package response

import "testing"

func TestSuccessEnvelope(t *testing.T) {
	got := Success(map[string]any{"uid": int64(11)})
	if got.ErrCode != 0 || got.ErrMsg != "成功！" {
		t.Fatalf("unexpected envelope: %+v", got)
	}
	if got.Data.(map[string]any)["uid"] != int64(11) {
		t.Fatalf("unexpected data: %+v", got.Data)
	}
}

func TestUnauthorizedEnvelope(t *testing.T) {
	got := Error(40011, "请登录...")
	if got.ErrCode != 40011 || got.ErrMsg == "" || got.Data != nil {
		t.Fatalf("unexpected error envelope: %+v", got)
	}
}
