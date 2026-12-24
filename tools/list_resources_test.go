package tools

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/otsukatsuka/orbstack-mcp/docker"
)

const imageLines = `{"ID":"aaaaaaaaaaaa","Repository":"shop-web","Tag":"latest","Size":"222MB","CreatedAt":"2026-01-02 08:18:42 +0900 KST","Containers":"1"}
{"ID":"bbbbbbbbbbbb","Repository":"<none>","Tag":"<none>","Size":"4GB","CreatedAt":"2026-01-01 11:38:16 +0900 KST","Containers":"0"}
{"ID":"aaaaaaaaaaaa","Repository":"registry.test/shop-web","Tag":"1.2","Size":"222MB","CreatedAt":"2026-01-02 08:18:42 +0900 KST","Containers":"1"}
`

func TestHandleListImages(t *testing.T) {
	const (
		tagged   = "aaaaaaaaaaaa  222MB  2026-01-02 08:18:42 +0900 KST  containers: 1  shop-web:latest, registry.test/shop-web:1.2\n"
		untagged = "bbbbbbbbbbbb  4GB  2026-01-01 11:38:16 +0900 KST  containers: 0  <none>:<none>\n"
	)
	cases := []struct {
		name string
		want string
	}{
		{"", tagged + untagged},
		{"web:1.", tagged},
		{"<none>", untagged},
		{"SHOP", `No images found matching "SHOP".`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mock := docker.NewMock()
			mock.On("images -a --format {{json .}}", imageLines, nil)
			got, err := handleListImages(context.Background(), mock, listImagesArgs{Name: c.name})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

func TestHandleListImages_Empty(t *testing.T) {
	mock := docker.NewMock()
	mock.On("images -a --format {{json .}}", "", nil)
	got, err := handleListImages(context.Background(), mock, listImagesArgs{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "No images found." {
		t.Errorf("got %q", got)
	}
}

func TestHandleListImages_BadJSON(t *testing.T) {
	mock := docker.NewMock()
	mock.On("images -a --format {{json .}}", "not json", nil)
	_, err := handleListImages(context.Background(), mock, listImagesArgs{})
	if err == nil || !strings.Contains(err.Error(), "failed to parse docker JSON") {
		t.Errorf("expected parse error, got %v", err)
	}
}

const psLines = `{"Names":"shop-web-1","State":"running","Networks":"shop_default,proxy","Mounts":"/home/user/private-dir,shop_data","Command":"\"run --token cmd-marker\"","Labels":"k=label-marker"}
{"Names":"shop-db-1","State":"exited","Networks":"shop_default","Mounts":"shop_data"}
`

func TestHandleListNetworks(t *testing.T) {
	const shop = "shop_default: shop-web-1, shop-db-1 (exited)\n"
	cases := []struct {
		name string
		want string
	}{
		{"", "bridge: (no containers)\n" + shop + "proxy: shop-web-1\n"},
		{"shop", shop},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mock := docker.NewMock()
			mock.On("network ls --format {{json .}}", `{"Name":"bridge"}
{"Name":"shop_default"}
{"Name":"proxy"}
`, nil)
			mock.On("ps -a --no-trunc --format {{json .}}", psLines, nil)
			got, err := handleListNetworks(context.Background(), mock, listNetworksArgs{Name: c.name})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Errorf("got:\n%s\nwant:\n%s", got, c.want)
			}
		})
	}
}

// The exact comparison also shows that host paths, commands and labels are not output.
func TestHandleListVolumes(t *testing.T) {
	mock := docker.NewMock()
	mock.On("volume ls --format {{json .}}", `{"Name":"shop_data"}
{"Name":"shop_data_old"}
`, nil)
	mock.On("ps -a --no-trunc --format {{json .}}", psLines, nil)
	got, err := handleListVolumes(context.Background(), mock, listVolumesArgs{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "shop_data: shop-web-1, shop-db-1 (exited)\nshop_data_old: (no containers)\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestHandleListVolumes_SameVolumeTwice(t *testing.T) {
	mock := docker.NewMock()
	mock.On("volume ls --format {{json .}}", `{"Name":"shop_data"}
{"Name":"shop_logs"}
`, nil)
	mock.On("ps -a --no-trunc --format {{json .}}", `{"Names":"shop-web-1","State":"running","Mounts":"shop_data,shop_logs,shop_data"}
{"Names":"shop-db-1","State":"exited","Mounts":"shop_data"}
`, nil)
	got, err := handleListVolumes(context.Background(), mock, listVolumesArgs{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "shop_data: shop-web-1, shop-db-1 (exited)\nshop_logs: shop-web-1\n"
	if got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestHandleListNetworks_NoMatch(t *testing.T) {
	mock := docker.NewMock()
	mock.On("network ls --format {{json .}}", `{"Name":"bridge"}`, nil)
	got, err := handleListNetworks(context.Background(), mock, listNetworksArgs{Name: "zzz"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != `No networks found matching "zzz".` {
		t.Errorf("got %q", got)
	}
	if n := len(mock.Calls()); n != 1 {
		t.Errorf("expected 1 docker call, got %d", n)
	}
}

func TestHandleListVolumes_NoMatch(t *testing.T) {
	mock := docker.NewMock()
	mock.On("volume ls --format {{json .}}", `{"Name":"shop_data"}`, nil)
	got, err := handleListVolumes(context.Background(), mock, listVolumesArgs{Name: "zzz"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != `No volumes found matching "zzz".` {
		t.Errorf("got %q", got)
	}
	if n := len(mock.Calls()); n != 1 {
		t.Errorf("expected 1 docker call, got %d", n)
	}
}

func TestHandleListVolumes_PsError(t *testing.T) {
	mock := docker.NewMock()
	mock.On("volume ls --format {{json .}}", `{"Name":"shop_data"}`, nil)
	mock.On("ps -a --no-trunc --format {{json .}}", "", errors.New("boom"))
	_, err := handleListVolumes(context.Background(), mock, listVolumesArgs{})
	if err == nil || !strings.Contains(err.Error(), "failed to list containers") {
		t.Errorf("expected container list error, got %v", err)
	}
}
