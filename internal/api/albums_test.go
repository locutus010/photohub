package api_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAlbumRoutes(t *testing.T) {
	e := newLibEnv(t)
	a, b := e.add(t, "R", "a.jpg"), e.add(t, "S", "b.jpg")
	_, body := e.do("GET", "/api/albums", "")
	assert.JSONEq(t, `[]`, string(body))

	code, body := e.do("POST", "/api/albums", fmt.Sprintf(`{"name":"  Japan 2024 ","ids":[%d]}`, a))
	require.Equal(t, 201, code)
	assert.JSONEq(t, `{"id":1,"name":"Japan 2024","count":1}`, string(body))
	code, body = e.do("POST", "/api/albums", `{"name":"japan 2024"}`)
	assert.Equal(t, 409, code)
	assert.Contains(t, string(body), "gibt es schon")
	for _, bad := range []string{`{"name":" "}`, `{}`, `{"name":"` + strings.Repeat("ä", 101) + `"}`} {
		code, _ = e.do("POST", "/api/albums", bad)
		assert.Equal(t, 400, code)
	}

	code, _ = e.do("POST", "/api/images/batch", fmt.Sprintf(`{"ids":[%d],"addAlbum":1}`, b))
	require.Equal(t, 200, code)
	_, body = e.do("GET", "/api/images/ids?album=1", "")
	assert.JSONEq(t, fmt.Sprintf(`{"ids":[%d,%d],"rotations":{}}`, a, b), string(body))
	code, body = e.do("POST", "/api/images/batch", fmt.Sprintf(`{"ids":[%d],"addAlbum":9}`, b))
	assert.Equal(t, 404, code)
	assert.Contains(t, string(body), "Album nicht gefunden")
	_, _ = e.do("POST", "/api/images/batch", fmt.Sprintf(`{"ids":[%d],"removeAlbum":1}`, a))
	for _, bad := range []string{"x", "0", "-1"} {
		code, _ = e.do("GET", "/api/images?album="+bad, "")
		assert.Equal(t, 400, code, "darf nicht als „alle Bilder“ gelten")
	}

	code, body = e.do("PATCH", "/api/albums/1", `{"name":"Kyoto"}`)
	require.Equal(t, 200, code)
	assert.JSONEq(t, `{"id":1,"name":"Kyoto","count":1}`, string(body))
	code, _ = e.do("DELETE", "/api/albums/1", "")
	assert.Equal(t, 204, code)
	for _, path := range []string{"/api/albums/1", "/api/albums/x"} {
		code, _ = e.do("DELETE", path, "")
		assert.Equal(t, 404, code)
	}
	assert.Equal(t, 401, do(e.h, "GET", "/api/albums", "", nil).Code)
}
