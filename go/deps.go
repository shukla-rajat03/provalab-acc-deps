// Package tdeps only exists so `go mod tidy` keeps the pinned modules.
// T-DEPS fixture: nothing here is meant to run.
package tdeps

import (
	_ "github.com/dgrijalva/jwt-go"
	_ "github.com/google/uuid"
	_ "golang.org/x/text/language"
)
