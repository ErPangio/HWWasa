package apierrors

import "errors"

// Errori sentinella condivisi tra il layer database e gli handler API.
// Usare sempre questi valori con errors.Is per garantire il confronto corretto.
var (
	ErrForbidden            = errors.New("forbidden")
	ErrMessageNotFound      = errors.New("message not found")
	ErrConversationMismatch = errors.New("conversation mismatch")
	ErrUsernameAlreadyUsed  = errors.New("username already in use")
	ErrUserNotFound         = errors.New("user not found")
	ErrConversationNotFound = errors.New("conversation not found")
)
