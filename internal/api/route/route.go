package route

import (
	"fmt"
	"strings"
)

type Route struct {
	prefix string
}

func New(prefix string) *Route {
	return &Route{
		prefix: fmt.Sprintf("/%s/", strings.TrimLeft(strings.TrimRight(prefix, "/"), "/")),
	}
}

func (r *Route) Upload() string {
	return fmt.Sprintf("%sentities", r.prefix)
}

func (r *Route) Evidence(filename string) string {
	return fmt.Sprintf("%sevidence/%s", r.prefix, filename)
}

func (r *Route) Dossier(ID string) string {
	return fmt.Sprintf("%sentities/%s", r.prefix, ID)
}
