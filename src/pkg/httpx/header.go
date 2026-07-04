package httpx

type Header map[string][]string

func (h Header) Add(key string, value string) {
	h[key] = append(h[key], value)
}

func (h Header) Get(key string) string {
	if h == nil {
		return ""
	}
	v := h[key]
	if len(v) == 0 {
		return ""
	}

	return v[0]
}

func (h Header) Values(key string) []string {
	if h == nil {
		return nil
	}
	return h[key]
}

func (h Header) Set(key string, value string) {
	h[key] = []string{value}
}

func (h Header) Del(key string) {
	delete(h, key)
}
