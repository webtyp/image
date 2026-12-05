package frontend

import (
	"webtyp.com/fmt"
)

// ErrUnsupported indica que el navegador no ofrece OffscreenCanvas y por
// tanto no puede comprimir.
var ErrUnsupported = fmt.Errf("image/browser: el navegador no soporta OffscreenCanvas")
