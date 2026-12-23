package api_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTimelineRoute(t *testing.T) {
	e := newLibEnv(t)
	id := e.add(t, "R", "a.jpg")
	require.NoError(t, e.db.SetRotation(id, 180))
	code, body := e.do("GET", "/api/images/timeline?order=desc", "")
	require.Equal(t, 200, code)
	assert.JSONEq(t, fmt.Sprintf(`{"months":[{"month":"","count":1}],"images":[[%d,3840,2160,180]]}`, id), string(body))
	_, body = e.do("GET", "/api/images/timeline?q=nichts", "")
	assert.JSONEq(t, `{"months":[],"images":[]}`, string(body))
}

func TestBatchRoute(t *testing.T) {
	e := newLibEnv(t)
	a, b := e.add(t, "R", "a.jpg"), e.add(t, "R", "b.jpg")
	code, body := e.do("POST", "/api/images/batch",
		fmt.Sprintf(`{"ids":[%d,%d],"favorite":true,"turn":90,"addTags":["Meer"]}`, a, b))
	require.Equal(t, 200, code)
	assert.JSONEq(t, `{"changed":2}`, string(body))
	v, err := e.db.GetImage(b)
	require.NoError(t, err)
	assert.Equal(t, []any{true, 90, []string{"Meer"}}, []any{v.Favorite, v.Rotation, v.Tags})
	for _, bad := range []string{`{"ids":[1],"rating":6}`, `{"ids":[1],"turn":45}`, `{"ids":"alle"}`} {
		code, _ := e.do("POST", "/api/images/batch", bad)
		assert.Equal(t, 400, code, bad)
	}
	assert.Equal(t, 401, do(e.h, "POST", "/api/images/batch", `{"ids":[1],"rating":1}`, nil).Code)
}

func TestPlacesRouteAndFilter(t *testing.T) {
	e := newLibEnv(t)
	id := e.add(t, "R", "a.jpg")
	_, body := e.do("GET", fmt.Sprintf("/api/images/%d", id), "")
	assert.Contains(t, string(body), `"place":null`)
	_, err := e.db.UpdatePlaces(1, 10, nil) // ohne GPS wird nicht gesucht
	require.NoError(t, err)
	code, body := e.do("GET", "/api/places", "")
	require.Equal(t, 200, code)
	assert.JSONEq(t, `[]`, string(body))
	_, body = e.do("GET", "/api/images?place=JP", "")
	assert.Contains(t, string(body), `"total":0`)

}
