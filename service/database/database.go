package database

import (
	"database/sql"
	"errors"
	"fmt"
)

// AppDatabase è l'interfaccia che definisce tutte le operazioni
// che possiamo fare sul database di WASAText.
// Il layer API (api.go) conosce solo questa interfaccia,
// non sa nulla di SQLite o di come i dati sono salvati fisicamente.
type AppDatabase interface {

	// --- Utenti ---
	// CreateOrLoginUser crea un nuovo utente o lo restituisce se esiste già
	CreateOrLoginUser(username string) (User, error)
	// UpdateUsername aggiorna il nome di un utente
	UpdateUsername(userID string, newUsername string) error
	// UpdateUserPhoto aggiorna la foto profilo di un utente
	UpdateUserPhoto(userID string, photoData []byte) error
	// GetUser restituisce un utente dal suo ID
	GetUser(userID string) (User, error)

	// --- Conversazioni ---
	// GetConversations restituisce tutte le conversazioni di un utente
	GetConversations(userID string) ([]Conversation, error)
	// GetConversation restituisce una singola conversazione
	GetConversation(conversationID string, userID string) (Conversation, error)

	// --- Messaggi ---
	// CreateMessage salva un nuovo messaggio in una conversazione
	CreateMessage(conversationID string, senderID string, content string, msgType string, replyToID *string) (Message, error)
	// DeleteMessage cancella un messaggio
	DeleteMessage(messageID string, userID string) error
	// ForwardMessage inoltra un messaggio in un'altra conversazione
	ForwardMessage(messageID string, targetConversationID string, senderID string) (Message, error)

	// --- Reazioni ---
	// AddReaction aggiunge una reazione a un messaggio
	AddReaction(messageID string, userID string, reaction string) error
	// RemoveReaction rimuove una reazione da un messaggio
	RemoveReaction(messageID string, userID string, reactionID string) error

	// --- Gruppi ---
	// AddMemberToGroup aggiunge un membro a un gruppo
	AddMemberToGroup(groupID string, userID string, requesterID string) error
	// RemoveMemberFromGroup rimuove un membro da un gruppo
	RemoveMemberFromGroup(groupID string, userID string) error
	// UpdateGroupName aggiorna il nome di un gruppo
	UpdateGroupName(groupID string, name string, userID string) error
	// UpdateGroupPhoto aggiorna la foto di un gruppo
	UpdateGroupPhoto(groupID string, photoData []byte, userID string) error

	// --- Sistema ---
	// Ping verifica che il database sia raggiungibile
	Ping() error
}

// User rappresenta un utente nel database
type User struct {
	ID       string
	Username string
	Photo    []byte
}

// Conversation rappresenta una conversazione nel database
type Conversation struct {
	ID       string
	Name     string
	IsGroup  bool
	Members  []User
	Messages []Message
	Photo    []byte
}

// Message rappresenta un messaggio nel database
type Message struct {
	ID             string
	ConversationID string
	SenderID       string
	Content        string
	Type           string // "text" o "photo"
	ReplyToID      *string
	Timestamp      string
	Reactions      []Reaction
}

// Reaction rappresenta una reazione a un messaggio
type Reaction struct {
	ID       string
	UserID   string
	Reaction string
}

// appdbimpl è la struttura concreta che implementa AppDatabase usando SQLite.
// Il nome inizia con lettera minuscola quindi è privata al package database.
type appdbimpl struct {
	c *sql.DB
}

// New crea una nuova istanza di AppDatabase collegata al database SQLite.
// Crea anche tutte le tabelle necessarie se non esistono ancora.
func New(db *sql.DB) (AppDatabase, error) {
	if db == nil {
		return nil, errors.New("il database SQLite è obbligatorio")
	}

	// Abilitiamo le foreign keys in SQLite
	// (di default SQLite non le controlla, dobbiamo abilitarle)
	_, err := db.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		return nil, fmt.Errorf("errore abilitazione foreign keys: %w", err)
	}

	// Creiamo tutte le tabelle se non esistono ancora
	err = createTables(db)
	if err != nil {
		return nil, fmt.Errorf("errore creazione tabelle: %w", err)
	}

	return &appdbimpl{c: db}, nil
}

// createTables crea tutte le tabelle del database se non esistono.
// Viene chiamata una volta sola all'avvio del server.
func createTables(db *sql.DB) error {

	// Tabella degli utenti
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id       TEXT PRIMARY KEY,
			username TEXT NOT NULL UNIQUE,
			photo    BLOB
		);
	`)
	if err != nil {
		return fmt.Errorf("errore creazione tabella users: %w", err)
	}

	// Tabella delle conversazioni
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS conversations (
			id       TEXT PRIMARY KEY,
			name     TEXT,
			is_group INTEGER NOT NULL DEFAULT 0,
			photo    BLOB
		);
	`)
	if err != nil {
		return fmt.Errorf("errore creazione tabella conversations: %w", err)
	}

	// Tabella dei membri delle conversazioni
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS conversation_members (
			conversation_id TEXT NOT NULL,
			user_id         TEXT NOT NULL,
			PRIMARY KEY (conversation_id, user_id),
			FOREIGN KEY (conversation_id) REFERENCES conversations(id),
			FOREIGN KEY (user_id) REFERENCES users(id)
		);
	`)
	if err != nil {
		return fmt.Errorf("errore creazione tabella conversation_members: %w", err)
	}

	// Tabella dei messaggi
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS messages (
			id              TEXT PRIMARY KEY,
			conversation_id TEXT NOT NULL,
			sender_id       TEXT NOT NULL,
			content         TEXT,
			type            TEXT NOT NULL DEFAULT 'text',
			reply_to_id     TEXT,
			timestamp       TEXT NOT NULL,
			FOREIGN KEY (conversation_id) REFERENCES conversations(id),
			FOREIGN KEY (sender_id) REFERENCES users(id)
		);
	`)
	if err != nil {
		return fmt.Errorf("errore creazione tabella messages: %w", err)
	}

	// Tabella delle reazioni ai messaggi
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS reactions (
			id         TEXT PRIMARY KEY,
			message_id TEXT NOT NULL,
			user_id    TEXT NOT NULL,
			reaction   TEXT NOT NULL,
			FOREIGN KEY (message_id) REFERENCES messages(id),
			FOREIGN KEY (user_id) REFERENCES users(id)
		);
	`)
	if err != nil {
		return fmt.Errorf("errore creazione tabella reactions: %w", err)
	}

	return nil
}

// Ping verifica che il database sia raggiungibile.
// Viene chiamato da liveness.go per il controllo salute del server.
func (db *appdbimpl) Ping() error {
	return db.c.Ping()
}