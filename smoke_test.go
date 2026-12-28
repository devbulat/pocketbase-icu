//go:build sqlite_icu

package main

import (
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase"
)

func TestUnicodeLike(t *testing.T) {
	app := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir: t.TempDir(),
		DBConnect:      icuDBConnect,
	})
	if err := app.Bootstrap(); err != nil {
		t.Fatal(err)
	}
	defer app.ClearBootstrap()
	var matches int
	if err := app.DB().NewQuery("SELECT 'ПрИвЕт' LIKE '%привет%'").Row(&matches); err != nil {
		t.Fatal(err)
	}
	if matches != 1 {
		t.Fatal("Unicode LIKE failed")
	}
}
