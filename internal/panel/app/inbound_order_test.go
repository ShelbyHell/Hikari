package app

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"mikan/internal/panel/domain"
	"mikan/internal/panel/settings"
	"mikan/internal/panel/store/db"
)

func TestInboundOrder(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	if err := domain.Seed(ctx, h.st, h.now); err != nil {
		t.Fatal(err)
	}
	if err := settings.Set(ctx, settings.New(h.st.Q), settings.KeyPublicHost, "203.0.113.10"); err != nil {
		t.Fatal(err)
	}
	tariffs, err := h.st.Q.ListTariffs(ctx)
	if err != nil {
		t.Fatal(err)
	}
	clock := func() time.Time { return h.now }
	u, err := domain.NewUsers(h.st, domain.NewPool(h.st, clock), noChanges{}, clock).Create(ctx, domain.CreateInput{Name: "a", TariffID: tariffs[1].ID})
	if err != nil {
		t.Fatal(err)
	}
	const path = "/" + adminPath + "/api/v1/inbounds/order"
	if resp, _ := h.do(http.MethodDelete, path, nil, nil); resp.StatusCode != http.StatusUnauthorized && resp.StatusCode != http.StatusForbidden {
		t.Fatalf("anonymous reset: %d", resp.StatusCode)
	}
	if resp, _ := h.login(password, ""); resp.StatusCode != http.StatusOK {
		t.Fatal("login")
	}
	csrf := map[string]string{"X-CSRF-Token": h.csrf}
	put := func(ids []int64, status int) {
		t.Helper()
		if resp, body := h.do(http.MethodPut, path, map[string]any{"ids": ids}, csrf); resp.StatusCode != status {
			t.Fatalf("put %v: %d %s", ids, resp.StatusCode, body)
		}
	}
	check := func(ids, defaults []int64, custom bool) {
		t.Helper()
		var out struct {
			IDs      []int64
			Defaults []int64 `json:"default_ids"`
			Custom   bool
		}
		resp, body := h.do(http.MethodGet, path, nil, nil)
		if resp.StatusCode != http.StatusOK || json.Unmarshal(body, &out) != nil || !slices.Equal(ids, out.IDs) || !slices.Equal(defaults, out.Defaults) || out.Custom != custom {
			t.Fatalf("want %v default %v custom %v, got %d %s", ids, defaults, custom, resp.StatusCode, body)
		}
	}
	links := func() []string {
		t.Helper()
		resp, body := h.do(http.MethodGet, "/"+subPath+"/"+u.SubToken, nil, map[string]string{"User-Agent": "Happ/3.4.1"})
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("subscription: %d %s", resp.StatusCode, body)
		}
		raw, err := base64.StdEncoding.DecodeString(string(body))
		if err != nil {
			t.Fatal(err)
		}
		return slices.DeleteFunc(strings.Split(strings.TrimSpace(string(raw)), "\n"), func(s string) bool { return strings.HasPrefix(s, "v2rayn://") })
	}
	rows, err := h.st.Q.ListInbounds(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]int64, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	check(ids, ids, false)
	before := links()
	if len(before) < 2 {
		t.Fatalf("need at least two available connections, got %v", before)
	}
	reversed := slices.Clone(ids)
	slices.Reverse(reversed)
	put([]int64{}, 422)
	put(ids[1:], 422)
	put(append(slices.Clone(ids[1:]), ids[1]), 422)
	put(append(slices.Clone(ids), 999999), 422)
	check(ids, ids, false)
	put(reversed, 204)
	check(reversed, ids, true)
	want := slices.Clone(before)
	slices.Reverse(want)
	if got := links(); !slices.Equal(got, want) {
		t.Fatalf("new order not applied immediately: %v", got)
	}
	row := rows[0]
	fresh, err := h.st.Q.CreateInbound(ctx, db.CreateInboundParams{NodeID: row.NodeID, Name: "later", Preset: row.Preset, Port: "32199", Config: row.Config, CreatedAt: h.now.Unix(), UpdatedAt: h.now.Unix()})
	if err != nil {
		t.Fatal(err)
	}
	put(reversed, 422)
	check(append(slices.Clone(reversed), fresh.ID), append(slices.Clone(ids), fresh.ID), true)
	if err := h.st.Q.DeleteInbound(ctx, fresh.ID); err != nil {
		t.Fatal(err)
	}
	if resp, body := h.do(http.MethodDelete, path, nil, csrf); resp.StatusCode != 204 {
		t.Fatalf("reset: %d %s", resp.StatusCode, body)
	}
	check(ids, ids, false)
	if got := links(); !slices.Equal(got, before) {
		t.Fatalf("reset not applied immediately: %v", got)
	}
}
