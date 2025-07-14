package router

type Router struct {
	Routes []*Route
}

func NewRouter() *Router {
	return &Router{}
}

func (r *Router) AddRoute(route *Route) {
	r.Routes = append(r.Routes, route)
}
