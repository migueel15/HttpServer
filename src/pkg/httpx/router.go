package httpx

type Handler interface {
	ServeHTTP(res ResponseWriter, req *Request)
}

type HandlerFunc func(res ResponseWriter, req *Request)

func (f HandlerFunc) ServeHTTP(res ResponseWriter, req *Request) {
	f(res, req)
}

type Router struct {
	routes map[string]Handler
}

func NewRouter() *Router {
	return &Router{routes: make(map[string]Handler)}
}

func (r *Router) Handle(method string, path string, h Handler) {
	key := method + " " + path
	r.routes[key] = h
}

func (r *Router) HandleFunc(method string, path string, h func(ResponseWriter, *Request)) {
	r.Handle(method, path, HandlerFunc(h))
}

func (r *Router) ServeHTTP(res ResponseWriter, req *Request) {
	key := req.Method + " " + req.URL

	handler, ok := r.routes[key]
	if !ok {
		res.Header().Set("Content-Type", "text/plain")
		res.WriteHeader(404)
		res.Write([]byte("404 not found"))
		return
	}

	handler.ServeHTTP(res, req)
}
