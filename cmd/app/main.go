package main

import (
	"matheusferro/bigdata/internal/handlers"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/hlog"
)

func main() {
	h := server.Default(server.WithHostPorts("127.0.0.1:8080"))
	hlog.SetLevel(hlog.LevelDebug)

	registerRoutes(h)

	h.Spin()
}

func registerRoutes(h *server.Hertz) {
	v1Group := h.Group("v1")
	v1Group.GET("/get", handlers.NewBigDataHandler().Handle)
	routeInfo := h.Routes()
	hlog.Info(routeInfo)
}
