// Package framework pins the version of laravel/go-framework that lessons can
// import, and names the packages that go to the browser.
package framework

import (
	_ "go.laravel.com/routing"
	_ "go.laravel.com/validation/rule"
	_ "go.laravel.com/web"
)
