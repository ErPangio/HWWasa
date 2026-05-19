package api

import (
	"net/http"
)

func (rt *_router) Handler() http.Handler {

	// ROTTE PUBBLICHE
	rt.router.POST("/session", rt.doLogin)
	rt.router.GET("/liveness", rt.liveness)

	// ROTTE PROTETTE - Utenti
	rt.router.PUT("/users/settings/username", rt.wrap(rt.setMyUserName))
	rt.router.PUT("/users/settings/profile_photo", rt.wrap(rt.setMyPhoto))
	rt.router.GET("/users", rt.wrap(rt.getUsers))
	rt.router.GET("/users/:userId", rt.wrap(rt.getUser))

	// ROTTE PROTETTE - Conversazioni
	rt.router.POST("/conversations", rt.wrap(rt.createConversation))
	rt.router.GET("/conversations", rt.wrap(rt.getMyConversations))
	rt.router.GET("/conversations/:conversationId", rt.wrap(rt.getConversation))

	// ROTTE PROTETTE - Messaggi
	rt.router.GET("/conversations/:conversationId/messages", rt.wrap(rt.getMessages))
	rt.router.POST("/conversations/:conversationId/messages", rt.wrap(rt.sendMessage))
	rt.router.DELETE("/conversations/:conversationId/messages/:messageId", rt.wrap(rt.deleteMessage))
	rt.router.PATCH("/conversations/:conversationId/messages/:messageId", rt.wrap(rt.editMessage))
	rt.router.POST("/conversations/:conversationId/messages/:messageId/forward", rt.wrap(rt.forwardMessage))
	rt.router.POST("/conversations/:conversationId/messages/:messageId/reactions", rt.wrap(rt.commentMessage))
	rt.router.DELETE("/conversations/:conversationId/messages/:messageId/reactions", rt.wrap(rt.uncommentMessage))
	rt.router.PUT("/conversations/:conversationId/messages/:messageId/status", rt.wrap(rt.updateMessageStatus))

	// ROTTE PROTETTE - Gruppi / Membri
	rt.router.POST("/conversations/:conversationId/members", rt.wrap(rt.addToGroup))
	rt.router.DELETE("/conversations/:conversationId/members", rt.wrap(rt.leaveGroup))
	rt.router.DELETE("/conversations/:conversationId/members/:userId", rt.wrap(rt.removeMember))
	rt.router.PUT("/conversations/:conversationId/settings/group_name", rt.wrap(rt.setGroupName))
	rt.router.PUT("/conversations/:conversationId/settings/photo", rt.wrap(rt.setGroupPhoto))

	return rt.router
}
