package transport

func (server *Server) MountHandlers() {
	locationRouter := server.Router.PathPrefix("/location").Subrouter()
	tokenRouter := server.Router.PathPrefix("/token").Subrouter()

	tokenRouter.HandleFunc("/generate", server.HandleGenerateAccessToken)
	locationRouter.HandleFunc("/{location}", server.GetLocation)

	locationRouter.Use(ApiAuthMiddleware(server))
}
