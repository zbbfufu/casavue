package main

import (
	"testing"

	gatewayv1 "sigs.k8s.io/gateway-api/apis/v1"
)

func TestDedupeByURLPrefersHTTPS(t *testing.T) {
	items := map[string]DashEntry{
		"home/app-ingress": entry("http://app.example.com"),
		"home/app-route":   entry("https://app.example.com/"),
		"home/other":       entry("http://other.example.com"),
	}
	got := dedupeByURL(items)
	if len(got) != 2 {
		t.Fatalf("expected 2 items, got %d: %v", len(got), got)
	}
	if _, ok := got["home/app-route"]; !ok {
		t.Errorf("the https:// item should have been kept: %v", got)
	}
	if _, ok := got["home/other"]; !ok {
		t.Errorf("an unrelated item should have been kept: %v", got)
	}
}

func TestDedupeByURLSameSchemeIsDeterministic(t *testing.T) {
	items := map[string]DashEntry{
		"b/app": entry("https://APP.example.com:443/"),
		"a/app": entry("https://app.example.com"),
	}
	for i := 0; i < 20; i++ {
		got := dedupeByURL(items)
		if len(got) != 1 {
			t.Fatalf("expected 1 item, got %d", len(got))
		}
		if _, ok := got["a/app"]; !ok {
			t.Fatalf("the smallest key should win: %v", got)
		}
	}
}

func TestDedupeByURLKeepsDistinctLinks(t *testing.T) {
	items := map[string]DashEntry{
		"a": entry("https://app.example.com/one"),
		"b": entry("https://app.example.com/two"),
		"c": entry("https://app.example.com:8443"),
		"d": entry("not a url"),
		"e": entry("not a url"),
	}
	if got := dedupeByURL(items); len(got) != len(items) {
		t.Errorf("no item should have been dropped, got %v", got)
	}
}

// An Ingress and an HTTPRoute of the same name both reach the store, so the
// deduplication can pick the https:// one instead of the last one written.
func TestIngressAndHTTPRouteOfSameNameDoNotCollide(t *testing.T) {
	ingress := immichIngress()
	route := immichRoute(gatewayv1.ParentReference{Name: "home"})
	route.Namespace, route.Name = ingress.Namespace, ingress.Name
	if storeKey(ingress) == storeKey(route) {
		t.Fatalf("an Ingress and an HTTPRoute must not share a store key: %q", storeKey(ingress))
	}
}
