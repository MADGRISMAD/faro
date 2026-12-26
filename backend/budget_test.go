package main

import (
	"context"
	"net/http/httptest"
	"strconv"
	"testing"
)

// Sin tope (budget_microusd NULL): ni el presupuesto ni el límite por hora detienen la IA, y el gasto se sigue contando.
func TestCuentaSinTope(t *testing.T) {
	app := testApp(t)
	server := httptest.NewServer(app.Routes())
	defer server.Close()
	cookie, csrf, tenant := registerTest(t, server)
	if _, me, _ := request(t, server, "GET", "/auth/me", nil, cookie, "", ""); me["budget_microusd"] != float64(500000) {
		t.Fatalf("una cuenta nueva conserva su crédito de prueba: %#v", me)
	}
	if _, e := app.DB.Exec(`UPDATE tenants SET budget_microusd=NULL,spent_microusd=900000000 WHERE id=$1`, tenant); e != nil {
		t.Fatal(e)
	}
	_, site, _ := request(t, server, "POST", "/sites", map[string]any{"name": "Taller", "domain": "example-" + token() + ".test", "canonical_url": "http://localhost:18082", "blog_prefix": "/blog", "brand_description": "Prueba", "tone": "Claro"}, cookie, csrf, "")
	payload := map[string]any{"topic": "Mantenimiento", "business": "Taller", "audience": "Conductores", "keyword": nil}
	for i := range 12 { // más de las 10 por hora
		if code, body, _ := request(t, server, "POST", "/sites/"+site["id"].(string)+"/generations", payload, cookie, csrf, "k"+strconv.Itoa(i)); code != 200 {
			t.Fatalf("generación %d: %d %#v", i, code, body)
		}
	}
	// deja solo los trabajos de esta cuenta para que claim tome uno de ellos
	if _, e := app.DB.Exec(`UPDATE jobs SET status='failed' WHERE status='queued' AND tenant_id<>$1`, tenant); e != nil {
		t.Fatal(e)
	}
	item, e := app.claim(context.Background())
	if e != nil || item == nil || item.Tenant != tenant {
		t.Fatalf("claim: %v %#v", e, item)
	}
	if e = app.finish(context.Background(), item, ProviderResult{Err: context.Canceled}); e != nil {
		t.Fatal(e)
	}
	if code, me, _ := request(t, server, "GET", "/auth/me", nil, cookie, "", ""); code != 200 || me["budget_microusd"] != nil || me["spent_microusd"].(float64) < 900000000 {
		t.Fatalf("me: %d %#v", code, me)
	}
}
