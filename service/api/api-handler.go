package api

import (
	"net/http"

	"github.com/ErPangio/HWWasa/service/api/reqcontext"
	"github.com/julienschmidt/httprouter"
)

func (rt *_router) Handler() http.Handler {

	// ROTTE PUBBLICHE (senza autenticazione)
	rt.router.POST("/session", rt.doLogin)
	rt.router.GET("/liveness", rt.liveness)

	// ROTTE PROTETTE - Utenti
	rt.router.PUT("/users/:userId", rt.wrap(rt.setMyUserName))
	rt.router.PUT("/users/:userId/photo", rt.wrap(rt.setMyPhoto))

	// ROTTE PROTETTE - Conversazioni
	rt.router.GET("/conversations", rt.wrap(rt.getMyConversations))
	rt.router.GET("/conversations/:conversationId", rt.wrap(rt.getConversation))

	// ROTTE PROTETTE - Messaggi
	rt.router.POST("/conversations/:conversationId/messages",
		rt.wrap(rt.sendMessage))
	rt.router.DELETE("/conversations/:conversationId/messages/:messageId",
		rt.wrap(rt.deleteMessage))
	rt.router.POST("/conversations/:conversationId/messages/:messageId/forward",
		rt.wrap(rt.forwardMessage))
	rt.router.PUT("/conversations/:conversationId/messages/:messageId/reactions/:reactionId",
		rt.wrap(rt.commentMessage))
	rt.router.DELETE("/conversations/:conversationId/messages/:messageId/reactions/:reactionId",
		rt.wrap(rt.uncommentMessage))

	// ROTTE PROTETTE - Gruppi
	rt.router.PUT("/groups/:groupId/members/:userId", rt.wrap(rt.addToGroup))
	rt.router.DELETE("/groups/:groupId/members/:userId", rt.wrap(rt.leaveGroup))
	rt.router.PUT("/groups/:groupId/name", rt.wrap(rt.setGroupName))
	rt.router.PUT("/groups/:groupId/photo", rt.wrap(rt.setGroupPhoto))

	return rt.router
}

// =============================================================================
// FUNZIONI MOCK - segnaposto vuoti, da implementare nei prossimi step
// =============================================================================

func (rt *_router) doLogin(w http.ResponseWriter, r *http.Request, ps httprouter.Params) {
}

func (rt *_router) setMyUserName(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) setMyPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) getMyConversations(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) getConversation(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) sendMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) deleteMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) forwardMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) commentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) uncommentMessage(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) addToGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) leaveGroup(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) setGroupName(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}
func (rt *_router) setGroupPhoto(w http.ResponseWriter, r *http.Request, ps httprouter.Params, ctx reqcontext.RequestContext) {
}