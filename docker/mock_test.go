package docker

import (
	"context"
	"reflect"
	"testing"
)

func TestMockExecCombinedEnv_RecordsEnv(t *testing.T) {
	ctx := context.Background()
	m := NewMock()
	m.On("compose ps", "ok", nil)

	out, err := m.ExecCombinedEnv(ctx, []string{"A=1"}, "compose", "ps")
	if err != nil || out != "ok" {
		t.Fatalf("ExecCombinedEnv = %q, %v; want ok, nil", out, err)
	}
	if _, err := m.ExecCombined(ctx, "compose", "ps"); err != nil {
		t.Fatal(err)
	}
	if len(m.Calls()) != 2 {
		t.Errorf("calls = %d, want 2", len(m.Calls()))
	}
	if want := [][]string{{"A=1"}}; !reflect.DeepEqual(m.Envs(), want) {
		t.Errorf("Envs() = %v, want %v", m.Envs(), want)
	}
}
