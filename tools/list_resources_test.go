package tools

import (
	"context"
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
