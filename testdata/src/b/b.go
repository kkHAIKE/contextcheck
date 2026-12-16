package b // want package:"ctxCheck"

// b reaches context.Context only through net/http and ctxsource.
// It does not import context itself.

import (
	"net/http"

	"ctxsource"
)

func load() {
	ctxsource.Use(ctxsource.New())
}

func handler(w http.ResponseWriter, r *http.Request) {
	load() // want "Function `load` should pass the context parameter"
}
