package handler

import (
	"demo/app/meeting/api/internal/svc"
	"github.com/7134g/m_troops/go/common/ws"
	"github.com/zeromicro/go-zero/rest"
	"net/http"
)

func RegisterHandlersWS(server *rest.Server, serverCtx *svc.ServiceContext) {
	hub := ws.NewHub()
	go hub.Run()

	server.AddRoute(rest.Route{
		Method: http.MethodGet,
		Path:   "/ws",
		Handler: func(w http.ResponseWriter, r *http.Request) {
			_ = ws.DefaultServeWs(hub, w, r)
		},
	})
}
