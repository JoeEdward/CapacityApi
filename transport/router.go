package transport

func (server *Server) MountHandlers() {
	server.Router.HandleFunc("/location/{location}", server.GetLocation)
}
