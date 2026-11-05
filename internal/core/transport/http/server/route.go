package core_http_server

import "net/http"

// Route описывает единичный HTTP-маршрут (метод, путь и функцию-обработчик).
type Route struct {
	Method  string
	Path    string
	Handler http.HandlerFunc
}

// NewRoute создаёт описание HTTP-маршрута.
func NewRoute(
	method string,
	path string,
	handler http.HandlerFunc,
) Route {
	return Route{
		Method:  method,
		Path:    path,
		Handler: handler,
	}
}
