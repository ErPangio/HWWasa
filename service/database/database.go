package database

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	apierrors "github.com/ErPangio/HWWasa/service/apierrors"
)

// =============================================================================
// INTERFACCIA PUBBLICA
// =============================================================================

// AppDatabase è l'interfaccia che definisce tutte le operazioni sul database.
// Il layer API conosce solo questa interfaccia, non sa nulla di SQLite.
type AppDatabase interface {
	// Utenti
	CreateOrLoginUser(username string) (User, error)
	UpdateUsername(userID string, newUsername string) error
	UpdateUserPhoto(userID string, photoData []byte) error
	GetUser(userID string) (User, error)
	SearchUsers(username string) ([]User, error)

	// Conversazioni
	// All'interno di AppDatabase interface, aggiungi questa riga:
	CreateConversation(creatorID string, recipientUsername string) (Conversation, error)
	GetConversations(userID string) ([]Conversation, error)
	GetConversation(conversationID string, userID string) (Conversation, error)
	CreateGroup(creatorID string, groupName string) (Conversation, error)

	// Messaggi
	CreateMessage(conversationID string, senderID string, content string, msgType string, replyToID *string) (Message, error)
	DeleteMessage(conversationID string, messageID string, userID string) error
	EditMessage(conversationID string, messageID string, userID string, content string) (Message, error)
	ForwardMessage(messageID string, targetConversationID string, senderID string) (Message, error)
	UpdateMessageStatus(messageID string, userID string, status string) error
	GetMessages(conversationID, userID string) ([]Message, error)

	// Reazioni
	AddReaction(messageID string, userID string, reaction string) error
	RemoveReaction(messageID string, userID string, reaction string) error

	// Gruppi
	AddMemberToGroup(groupID string, userID string, requesterID string) error
	RemoveMemberFromGroup(groupID string, userID string) error
	UpdateGroupName(groupID string, name string, userID string) error
	UpdateGroupPhoto(groupID string, photoData []byte, userID string) error

	// Sistema
	Ping() error
}

// =============================================================================
// STRUCT DEI DATI
// =============================================================================

// User rappresenta un utente nel database
type User struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	Photo       []byte `json:"-"`
	PhotoBase64 string `json:"photo,omitempty"`
}

// Conversation rappresenta una conversazione nel database
type Conversation struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	IsGroup         bool      `json:"isGroup"`
	Members         []User    `json:"members"`
	Messages        []Message `json:"messages"`
	Photo           []byte    `json:"-"`
	PhotoBase64     string    `json:"photo,omitempty"`
	LastMessageText string    `json:"lastMessageText,omitempty"`
	LastMessageDate string    `json:"lastMessageDate,omitempty"`
}

// Message rappresenta un messaggio nel database
type Message struct {
	ID             string     `json:"id"`
	ConversationID string     `json:"conversationId"`
	SenderID       string     `json:"senderId"`
	SenderUsername string     `json:"senderUsername"`
	Content        string     `json:"content"`
	Type           string     `json:"type"`
	ReplyToID      *string    `json:"replyTo,omitempty"`
	Status         string     `json:"status,omitempty"`
	Timestamp      string     `json:"timestamp"`
	Reactions      []Reaction `json:"reactions"`
}

// Reaction rappresenta una reazione a un messaggio
type Reaction struct {
	ID       string `json:"id"`
	Emoji    string `json:"emoji"`
	Username string `json:"username"`
	UserID   string `json:"userId"`
}

// =============================================================================
// STRUTTURA INTERNA E COSTRUTTORE
// =============================================================================

// appdbimpl è la struttura concreta che implementa AppDatabase con SQLite
type appdbimpl struct {
	c *sql.DB
}

// New crea una nuova istanza di AppDatabase e crea le tabelle se non esistono
func New(db *sql.DB) (AppDatabase, error) {
	if db == nil {
		return nil, errors.New("il database SQLite è obbligatorio")
	}

	// Abilitiamo le foreign keys in SQLite
	_, err := db.Exec("PRAGMA foreign_keys = ON")
	if err != nil {
		return nil, fmt.Errorf("errore abilitazione foreign keys: %w", err)
	}

	// Creiamo le tabelle se non esistono
	if err = createTables(db); err != nil {
		return nil, fmt.Errorf("errore creazione tabelle: %w", err)
	}

	return &appdbimpl{c: db}, nil
}

// createTables crea tutte le tabelle del database se non esistono ancora
func createTables(db *sql.DB) error {

	// Tabella utenti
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

	// Tabella conversazioni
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

	// Tabella membri delle conversazioni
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

	// Tabella messaggi
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS messages (
			id              TEXT PRIMARY KEY,
			conversation_id TEXT NOT NULL,
			sender_id       TEXT NOT NULL,
			content         TEXT,
			type            TEXT NOT NULL DEFAULT 'text',
			reply_to_id     TEXT,
			timestamp       TEXT NOT NULL,
			status          TEXT NOT NULL DEFAULT 'sent',
			FOREIGN KEY (conversation_id) REFERENCES conversations(id) ON DELETE CASCADE,
			FOREIGN KEY (sender_id) REFERENCES users(id),
			FOREIGN KEY (reply_to_id) REFERENCES messages(id) ON DELETE SET NULL
		);
	`)
	if err != nil {
		return fmt.Errorf("errore creazione tabella messages: %w", err)
	}

	// Tabella reazioni
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS reactions (
			id         TEXT PRIMARY KEY,
			message_id TEXT NOT NULL,
			user_id    TEXT NOT NULL,
			reaction   TEXT NOT NULL,
			FOREIGN KEY (message_id) REFERENCES messages(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id)
		);
	`)
	if err != nil {
		return fmt.Errorf("errore creazione tabella reactions: %w", err)
	}

	return nil
}

// =============================================================================
// SISTEMA
// =============================================================================

// Ping verifica che il database sia raggiungibile
func (db *appdbimpl) Ping() error {
	return db.c.Ping()
}

// generateUUID genera un identificatore univoco casuale
func generateUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// =============================================================================
// UTENTI
// =============================================================================

// CreateOrLoginUser crea un nuovo utente o lo restituisce se esiste già
func (db *appdbimpl) CreateOrLoginUser(username string) (User, error) {
	// Cerchiamo se l'utente esiste già
	var user User
	err := db.c.QueryRow(
		"SELECT id, username FROM users WHERE username = ?",
		username,
	).Scan(&user.ID, &user.Username)

	if err == nil {
		// L'utente esiste già
		return user, nil
	}

	if !errors.Is(err, sql.ErrNoRows) {
		// Errore inaspettato
		return User{}, fmt.Errorf("errore ricerca utente: %w", err)
	}

	// L'utente non esiste, lo creiamo
	newID := generateUUID()
	_, err = db.c.Exec(
		"INSERT INTO users (id, username) VALUES (?, ?)",
		newID, username,
	)
	if err != nil {
		return User{}, fmt.Errorf("errore creazione utente: %w", err)
	}

	return User{ID: newID, Username: username}, nil
}

// verifdica se un username è già preso da un altro utente (escluso l'utente stesso)
func (db *appdbimpl) IsUsernameTakenByOtherUser(userID string, username string) (bool, error) {
	var exists int

	err := db.c.QueryRow(
		`SELECT 1
		 FROM users
		 WHERE username = ? AND id <> ?
		 LIMIT 1`,
		username, userID,
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("errore controllo username esistente: %w", err)
	}

	return true, nil
}

// UpdateUsername aggiorna il nome utente
func (db *appdbimpl) UpdateUsername(userID string, newUsername string) error {
	taken, err := db.IsUsernameTakenByOtherUser(userID, newUsername)
	if err != nil {
		return err
	}
	if taken {
		return apierrors.ErrUsernameAlreadyUsed
	}

	res, err := db.c.Exec(
		"UPDATE users SET username = ? WHERE id = ?",
		newUsername, userID,
	)
	if err != nil {
		return fmt.Errorf("errore aggiornamento username: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("errore verifica update username: %w", err)
	}
	if rows == 0 {
		return apierrors.ErrUserNotFound
	}

	return nil
}

// UpdateUserPhoto aggiorna la foto profilo
func (db *appdbimpl) UpdateUserPhoto(userID string, photoData []byte) error {
	_, err := db.c.Exec(
		"UPDATE users SET photo = ? WHERE id = ?",
		photoData, userID,
	)
	if err != nil {
		return fmt.Errorf("errore aggiornamento foto: %w", err)
	}
	return nil
}

// GetUser recupera un utente tramite il suo ID
func (db *appdbimpl) GetUser(userID string) (User, error) {
	var user User
	err := db.c.QueryRow(
		"SELECT id, username, photo FROM users WHERE id = ?",
		userID,
	).Scan(&user.ID, &user.Username, &user.Photo)
	if err != nil {
		return User{}, fmt.Errorf("errore recupero utente: %w", err)
	}
	return user, nil
}

// SearchUsers cerca utenti per username (ricerca parziale)
func (db *appdbimpl) SearchUsers(username string) ([]User, error) {
	rows, err := db.c.Query(
		`SELECT id, username FROM users WHERE username LIKE ?`,
		"%"+username+"%",
	)
	if err != nil {
		return nil, fmt.Errorf("SearchUsers: errore query: %w", err)
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username); err != nil {
			return nil, fmt.Errorf("SearchUsers: errore scan: %w", err)
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

// =============================================================================
// CONVERSAZIONI
// =============================================================================

// CreateConversation crea una nuova conversazione diretta tra due utenti
func (db *appdbimpl) CreateConversation(creatorID string, recipientUsername string) (Conversation, error) {
	// 1. Troviamo l'ID del destinatario tramite il suo username
	var recipient User
	err := db.c.QueryRow(
		"SELECT id, username FROM users WHERE username = ?",
		recipientUsername,
	).Scan(&recipient.ID, &recipient.Username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Conversation{}, fmt.Errorf("utente '%s' non trovato", recipientUsername)
		}
		return Conversation{}, fmt.Errorf("errore ricerca utente: %w", err)
	}

	// 2. Verifichiamo se esiste già una conversazione diretta tra questi due utenti
	var existingID string
	err = db.c.QueryRow(`
        SELECT cm1.conversation_id
        FROM conversation_members cm1
        JOIN conversation_members cm2 ON cm1.conversation_id = cm2.conversation_id
        JOIN conversations c ON c.id = cm1.conversation_id
        WHERE cm1.user_id = ? AND cm2.user_id = ? AND c.is_group = 0
    `, creatorID, recipient.ID).Scan(&existingID)
	if err == nil {
		// La conversazione esiste già: la restituiamo senza crearne una duplicata
		return Conversation{ID: existingID, Name: recipient.Username, IsGroup: false, Members: []User{}, Messages: []Message{}}, nil
	}

	// 3. Creiamo la nuova conversazione
	convID := generateUUID()
	_, err = db.c.Exec(
		"INSERT INTO conversations (id, name, is_group) VALUES (?, ?, 0)",
		convID, recipient.Username,
	)
	if err != nil {
		return Conversation{}, fmt.Errorf("errore creazione conversazione: %w", err)
	}

	// 4. Aggiungiamo entrambi i membri
	_, err = db.c.Exec(
		"INSERT INTO conversation_members (conversation_id, user_id) VALUES (?, ?), (?, ?)",
		convID, creatorID,
		convID, recipient.ID,
	)
	if err != nil {
		return Conversation{}, fmt.Errorf("errore aggiunta membri: %w", err)
	}

	return Conversation{
		ID:       convID,
		Name:     recipient.Username,
		IsGroup:  false,
		Members:  []User{},
		Messages: []Message{},
	}, nil
}

// GetConversations restituisce tutte le conversazioni di un utente
func (db *appdbimpl) GetConversations(userID string) ([]Conversation, error) {
	rows, err := db.c.Query(`
		SELECT 
			c.id, 
			CASE 
				WHEN c.is_group = 1 THEN c.name
				ELSE (
					SELECT u.username 
					FROM users u
					JOIN conversation_members cm2 ON u.id = cm2.user_id
					WHERE cm2.conversation_id = c.id
					AND u.id != ?
					LIMIT 1
				)
			END AS name,
			c.is_group, 
			CASE 
				WHEN c.is_group = 1 THEN c.photo
				ELSE (
					SELECT u.photo 
					FROM users u
					JOIN conversation_members cm2 ON u.id = cm2.user_id
					WHERE cm2.conversation_id = c.id
					AND u.id != ?
					LIMIT 1
				)
			END AS resolved_photo,
			COALESCE(MAX(m.timestamp), '') AS last_message_date
		FROM conversations c
		JOIN conversation_members cm ON c.id = cm.conversation_id
		LEFT JOIN messages m ON m.conversation_id = c.id
		WHERE cm.user_id = ?
		GROUP BY c.id, c.name, c.is_group, c.photo
		ORDER BY last_message_date DESC
	`, userID, userID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var conversations []Conversation
	for rows.Next() {
		var conv Conversation
		var lastMessageDate string
		if err := rows.Scan(
			&conv.ID,
			&conv.Name,
			&conv.IsGroup,
			&conv.Photo,
			&lastMessageDate,
		); err != nil {
			return nil, err
		}
		conv.LastMessageDate = lastMessageDate
		// Questo c'è in GetConversation (singola) — ma NON in GetConversations (lista)
		if len(conv.Photo) > 0 {
			conv.PhotoBase64 = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(conv.Photo)
		}

		// Recupera il testo dell'ultimo messaggio
		var lastText string
		err := db.c.QueryRow(`
            SELECT content FROM messages
            WHERE conversation_id = ?
            ORDER BY timestamp DESC
            LIMIT 1
        `, conv.ID).Scan(&lastText)
		if err == nil {
			conv.LastMessageText = lastText
		}

		conversations = append(conversations, conv)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return conversations, nil
}

// GetConversation restituisce una singola conversazione con i suoi messaggi
func (db *appdbimpl) GetConversation(conversationID string, userID string) (Conversation, error) {

	// Verifichiamo che l'utente sia membro della conversazione
	var count int
	err := db.c.QueryRow(`
		SELECT COUNT(*) FROM conversation_members
		WHERE conversation_id = ? AND user_id = ?
	`, conversationID, userID).Scan(&count)
	if err != nil {
		return Conversation{}, fmt.Errorf("check conversation membership: %w", err)
	}
	if count == 0 {
		return Conversation{}, apierrors.ErrForbidden
	}

	// Recuperiamo i dati della conversazione
	var conv Conversation
	var isGroup int
	err = db.c.QueryRow(`
		SELECT id, name, is_group, photo FROM conversations WHERE id = ?
	`, conversationID).Scan(&conv.ID, &conv.Name, &isGroup, &conv.Photo)
	if err != nil {
		return Conversation{}, fmt.Errorf("errore recupero conversazione: %w", err)
	}
	conv.IsGroup = isGroup == 1
	if len(conv.Photo) > 0 {
		conv.PhotoBase64 = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(conv.Photo)
	}

	// impostiamo il nome della conversazione: se è una chat diretta, deve essere l'username dell'altro membro
	if !conv.IsGroup {
		var otherUsername string
		err := db.c.QueryRow(`
			SELECT u.username
			FROM users u
			JOIN conversation_members cm ON u.id = cm.user_id
			WHERE cm.conversation_id = ? AND cm.user_id != ?
		`, conv.ID, userID).Scan(&otherUsername)
		if err == nil {
			conv.Name = otherUsername
		}
	}

	// Recuperiamo i membri della conversazione
	memberRows, err := db.c.Query(`
		SELECT u.id, u.username, u.photo FROM users u
		JOIN conversation_members cm ON u.id = cm.user_id
		WHERE cm.conversation_id = ?
	`, conversationID)
	if err != nil {
		return Conversation{}, fmt.Errorf("errore recupero membri: %w", err)
	}
	defer memberRows.Close()

	conv.Members = []User{}
	for memberRows.Next() {
		var member User
		if err := memberRows.Scan(&member.ID, &member.Username, &member.Photo); err != nil {
			return Conversation{}, fmt.Errorf("errore scan membro: %w", err)
		}
		if len(member.Photo) > 0 {
			member.PhotoBase64 = "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(member.Photo)
		}
		conv.Members = append(conv.Members, member)
	}

	if err = memberRows.Err(); err != nil {
		return Conversation{}, fmt.Errorf("memberRows error: %w", err)
	}

	// Recuperiamo i messaggi della conversazione
	msgRows, err := db.GetMessages(conversationID, userID)
	if err != nil {
		return Conversation{}, err
	}
	conv.Messages = msgRows

	return conv, nil
}

// =============================================================================
// MESSAGGI
// =============================================================================

// GetMessages restituisce tutti i messaggi di una conversazione, con reactions.
func (db *appdbimpl) GetMessages(conversationID string, userID string) ([]Message, error) {
	// Verifica che l'utente faccia parte della conversazione
	var count int
	err := db.c.QueryRow(
		`SELECT COUNT(*) FROM conversation_members WHERE conversation_id = ? AND user_id = ?`,
		conversationID, userID,
	).Scan(&count)
	if err != nil || count == 0 {
		return nil, apierrors.ErrForbidden
	}

	// Recupera i messaggi
	msgRows, err := db.c.Query(`
		SELECT m.id, m.conversation_id, m.sender_id, u.username,
		       m.content, m.type, m.reply_to_id, m.timestamp, m.status
		FROM messages m
		JOIN users u ON m.sender_id = u.id
		WHERE m.conversation_id = ?
		ORDER BY m.timestamp ASC
	`, conversationID)
	if err != nil {
		return nil, fmt.Errorf("GetMessages query: %w", err)
	}
	defer msgRows.Close()

	var messages []Message
	for msgRows.Next() {
		var msg Message
		if err := msgRows.Scan(
			&msg.ID, &msg.ConversationID, &msg.SenderID, &msg.SenderUsername,
			&msg.Content, &msg.Type, &msg.ReplyToID, &msg.Timestamp, &msg.Status,
		); err != nil {
			return nil, fmt.Errorf("GetMessages scan: %w", err)
		}
		msg.Reactions = []Reaction{}
		messages = append(messages, msg)
	}
	if err := msgRows.Err(); err != nil {
		return nil, fmt.Errorf("GetMessages rows: %w", err)
	}

	// Recupera le reactions per ogni messaggio
	for i := range messages {
		reactionRows, err := db.c.Query(`
			SELECT r.id, r.user_id, r.reaction, u.username
			FROM reactions r
			JOIN users u ON r.user_id = u.id
			WHERE r.message_id = ?
		`, messages[i].ID)
		if err != nil {
			return nil, fmt.Errorf("GetMessages reactions query: %w", err)
		}
		for reactionRows.Next() {
			var reaction Reaction
			if err := reactionRows.Scan(
				&reaction.ID, &reaction.UserID, &reaction.Emoji, &reaction.Username,
			); err != nil {
				reactionRows.Close()
				return nil, fmt.Errorf("GetMessages reaction scan: %w", err)
			}
			messages[i].Reactions = append(messages[i].Reactions, reaction)
		}

		if err = reactionRows.Err(); err != nil {
			reactionRows.Close()
			return nil, fmt.Errorf("reactionRows error: %w", err)
		}

		reactionRows.Close()
	}

	return messages, nil
}

// CreateMessage crea un nuovo messaggio nel database
func (db *appdbimpl) CreateMessage(conversationID string, senderID string, content string, msgType string, replyToID *string) (Message, error) {
	var conversationExists int
	err := db.c.QueryRow(`
		SELECT 1
		FROM conversations
		WHERE id = ?
		LIMIT 1
	`, conversationID).Scan(&conversationExists)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Message{}, apierrors.ErrConversationNotFound
		}
		return Message{}, fmt.Errorf("check conversation exists: %w", err)
	}

	isMember, err := db.isConversationMember(conversationID, senderID)
	if err != nil {
		return Message{}, fmt.Errorf("check sender membership: %w", err)
	}
	if !isMember {
		return Message{}, apierrors.ErrForbidden
	}

	if replyToID != nil && *replyToID != "" {
		var replyConversationID string
		err = db.c.QueryRow(`
			SELECT conversation_id
			FROM messages
			WHERE id = ?
			LIMIT 1
		`, *replyToID).Scan(&replyConversationID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return Message{}, apierrors.ErrMessageNotFound
			}
			return Message{}, fmt.Errorf("check reply target: %w", err)
		}

		if replyConversationID != conversationID {
			return Message{}, apierrors.ErrConversationMismatch
		}
	}

	id := generateUUID()
	timestamp := time.Now().UTC().Format(time.RFC3339)

	_, err = db.c.Exec(`
		INSERT INTO messages (id, conversation_id, sender_id, content, type, reply_to_id, timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, id, conversationID, senderID, content, msgType, replyToID, timestamp)
	if err != nil {
		return Message{}, fmt.Errorf("errore inserimento messaggio: %w", err)
	}

	return Message{
		ID:             id,
		ConversationID: conversationID,
		SenderID:       senderID,
		Content:        content,
		Type:           msgType,
		ReplyToID:      replyToID,
		Timestamp:      timestamp,
		Reactions:      []Reaction{},
	}, nil
}

// DeleteMessage cancella un messaggio (solo se l'utente è il mittente)
func (db *appdbimpl) DeleteMessage(conversationID string, messageID string, userID string) error {
	var dbConversationID string
	var senderID string

	err := db.c.QueryRow(`
		SELECT conversation_id, sender_id
		FROM messages
		WHERE id = ?
	`, messageID).Scan(&dbConversationID, &senderID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apierrors.ErrMessageNotFound
		}
		return fmt.Errorf("errore lookup messaggio: %w", err)
	}

	if dbConversationID != conversationID {
		return apierrors.ErrConversationMismatch
	}

	if senderID != userID {
		return apierrors.ErrForbidden
	}

	result, err := db.c.Exec(`
		DELETE FROM messages
		WHERE id = ?
	`, messageID)
	if err != nil {
		return fmt.Errorf("errore cancellazione messaggio: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("errore rows affected delete message: %w", err)
	}
	if rows == 0 {
		return apierrors.ErrMessageNotFound
	}

	return nil
}

// EditMessage aggiorna il contenuto di un messaggio.
// Verifica che chi fa la richiesta sia l'autore del messaggio.
// Corrisponde a PATCH /conversations/{id}/messages/{msgId} nella spec.
func (db *appdbimpl) EditMessage(conversationID string, messageID string, userID string, content string) (Message, error) {
	var msg Message
	var senderID string
	var replyToID sql.NullString

	err := db.c.QueryRow(
		`SELECT id, conversation_id, sender_id, content, type, reply_to_id, timestamp
		 FROM messages WHERE id = ?`,
		messageID,
	).Scan(
		&msg.ID,
		&msg.ConversationID,
		&senderID,
		&msg.Content,
		&msg.Type,
		&replyToID,
		&msg.Timestamp,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Message{}, apierrors.ErrMessageNotFound
	}
	if err != nil {
		return Message{}, fmt.Errorf("EditMessage query: %w", err)
	}

	if replyToID.Valid {
		reply := replyToID.String
		msg.ReplyToID = &reply
	} else {
		msg.ReplyToID = nil
	}

	if msg.ConversationID != conversationID {
		return Message{}, apierrors.ErrConversationMismatch
	}

	if senderID != userID {
		return Message{}, apierrors.ErrForbidden
	}

	_, err = db.c.Exec(
		`UPDATE messages SET content = ? WHERE id = ?`,
		content, messageID,
	)
	if err != nil {
		return Message{}, fmt.Errorf("EditMessage update: %w", err)
	}

	replyToID = sql.NullString{}

	err = db.c.QueryRow(
		`SELECT m.id, m.conversation_id, m.sender_id, u.username,
		        m.content, m.type, m.reply_to_id, m.timestamp
		 FROM messages m
		 JOIN users u ON u.id = m.sender_id
		 WHERE m.id = ?`,
		messageID,
	).Scan(
		&msg.ID,
		&msg.ConversationID,
		&msg.SenderID,
		&msg.SenderUsername,
		&msg.Content,
		&msg.Type,
		&replyToID,
		&msg.Timestamp,
	)
	if err != nil {
		return Message{}, fmt.Errorf("EditMessage reload: %w", err)
	}

	if replyToID.Valid {
		reply := replyToID.String
		msg.ReplyToID = &reply
	} else {
		msg.ReplyToID = nil
	}

	rows, err := db.c.Query(
		`SELECT r.id, u.username, r.reaction
		 FROM reactions r
		 JOIN users u ON u.id = r.user_id
		 WHERE r.message_id = ?`,
		messageID,
	)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var reaction Reaction
			if err := rows.Scan(&reaction.ID, &reaction.Username, &reaction.Emoji); err == nil {
				msg.Reactions = append(msg.Reactions, reaction)
			}
		}
		if err = rows.Err(); err != nil {
			return Message{}, fmt.Errorf("rows error: %w", err)
		}
	}

	if msg.Reactions == nil {
		msg.Reactions = []Reaction{}
	}

	return msg, nil
}

// ForwardMessage inoltra un messaggio in un'altra conversazione
func (db *appdbimpl) ForwardMessage(messageID string, targetConversationID string, senderID string) (Message, error) {
	var original Message

	err := db.c.QueryRow(`
		SELECT conversation_id, content, type
		FROM messages
		WHERE id = ?
		LIMIT 1
	`, messageID).Scan(&original.ConversationID, &original.Content, &original.Type)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Message{}, apierrors.ErrMessageNotFound
		}
		return Message{}, fmt.Errorf("messaggio originale non trovato: %w", err)
	}

	sourceMember, err := db.isConversationMember(original.ConversationID, senderID)
	if err != nil {
		return Message{}, fmt.Errorf("check source membership: %w", err)
	}
	if !sourceMember {
		return Message{}, apierrors.ErrForbidden
	}

	targetMember, err := db.isConversationMember(targetConversationID, senderID)
	if err != nil {
		return Message{}, fmt.Errorf("check target membership: %w", err)
	}

	// ! Se l'utente non è membro della conversazione di destinazione, dobbiamo verificare che la conversazione esista prima di restituire un errore di autorizzazione.
	if !targetMember {
		var conversationExists int
		err = db.c.QueryRow(`
			SELECT 1
			FROM conversations
			WHERE id = ?
			LIMIT 1
		`, targetConversationID).Scan(&conversationExists)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return Message{}, apierrors.ErrConversationNotFound
			}
			return Message{}, fmt.Errorf("check target conversation exists: %w", err)
		}
		return Message{}, apierrors.ErrForbidden
	}

	return db.CreateMessage(targetConversationID, senderID, original.Content, original.Type, nil)
}

// verifica se un utente è membro di una conversazione (usato internamente per autorizzazioni)
func (db *appdbimpl) isConversationMember(conversationID string, userID string) (bool, error) {
	var exists int

	err := db.c.QueryRow(`
		SELECT 1
		FROM conversation_members
		WHERE conversation_id = ? AND user_id = ?
		LIMIT 1
	`, conversationID, userID).Scan(&exists)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, nil
		}
		return false, fmt.Errorf("check conversation membership: %w", err)
	}

	return true, nil
}

// AddReaction aggiunge una reazione a un messaggio
func (db *appdbimpl) AddReaction(messageID string, userID string, reaction string) error {
	var existingID string
	err := db.c.QueryRow(
		"SELECT id FROM reactions WHERE message_id = ? AND user_id = ?",
		messageID, userID,
	).Scan(&existingID)

	if err == nil {
		_, err = db.c.Exec(
			"UPDATE reactions SET reaction = ? WHERE id = ?",
			reaction, existingID,
		)
		if err != nil {
			return fmt.Errorf("errore aggiornamento reaction: %w", err)
		}
		return nil
	}

	newID := generateUUID()
	_, err = db.c.Exec(
		"INSERT INTO reactions (id, message_id, user_id, reaction) VALUES (?, ?, ?, ?)",
		newID, messageID, userID, reaction,
	)
	if err != nil {
		return fmt.Errorf("errore inserimento reaction: %w", err)
	}

	return nil
}

// RemoveReaction rimuove una reazione da un messaggio
func (db *appdbimpl) RemoveReaction(messageID string, userID string, reaction string) error {
	res, err := db.c.Exec(
		"DELETE FROM reactions WHERE reaction = ? AND user_id = ? AND message_id = ?",
		reaction, userID, messageID,
	)
	if err != nil {
		return fmt.Errorf("remove reaction: %w", err)
	}

	rows, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check removed reaction rows: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("reaction not found")
	}

	return nil
}

// UpdateMessageStatus aggiorna lo stato di un messaggio (es. "read", "delivered")
func (db *appdbimpl) UpdateMessageStatus(messageID string, userID string, status string) error {
	_, err := db.c.Exec(
		`UPDATE messages SET status = ? WHERE id = ?`,
		status, messageID,
	)
	if err != nil {
		return fmt.Errorf("UpdateMessageStatus: errore aggiornamento: %w", err)
	}
	return nil
}

// =============================================================================
// GRUPPI
// =============================================================================

// CreateGroup crea una nuova conversazione di gruppo
func (db *appdbimpl) CreateGroup(creatorID string, groupName string) (Conversation, error) {
	convID := generateUUID()

	// Crea la conversazione con is_group = 1
	_, err := db.c.Exec(
		`INSERT INTO conversations (id, name, is_group) VALUES (?, ?, 1)`,
		convID, groupName,
	)
	if err != nil {
		return Conversation{}, fmt.Errorf("errore creazione gruppo: %w", err)
	}

	// Aggiungi il creatore come primo membro
	_, err = db.c.Exec(
		`INSERT INTO conversation_members (conversation_id, user_id) VALUES (?, ?)`,
		convID, creatorID,
	)
	if err != nil {
		return Conversation{}, fmt.Errorf("errore aggiunta creatore: %w", err)
	}

	return Conversation{
		ID:       convID,
		Name:     groupName,
		IsGroup:  true,
		Members:  []User{},
		Messages: []Message{},
	}, nil
}

// AddMemberToGroup aggiunge un membro a un gruppo
// Verifica che chi fa la richiesta (requesterID) sia già membro del gruppo
func (db *appdbimpl) AddMemberToGroup(groupID string, userID string, requesterID string) error {

	// Verifichiamo che chi fa la richiesta sia già membro del gruppo
	var count int
	err := db.c.QueryRow(`
		SELECT COUNT(*) FROM conversation_members
		WHERE conversation_id = ? AND user_id = ?
	`, groupID, requesterID).Scan(&count)
	if err != nil || count == 0 {
		return fmt.Errorf("non sei membro di questo gruppo")
	}

	// Aggiungiamo il nuovo membro
	_, err = db.c.Exec(`
		INSERT OR IGNORE INTO conversation_members (conversation_id, user_id)
		VALUES (?, ?)
	`, groupID, userID)
	if err != nil {
		return fmt.Errorf("errore aggiunta membro: %w", err)
	}
	return nil
}

// RemoveMemberFromGroup rimuove un membro da un gruppo
func (db *appdbimpl) RemoveMemberFromGroup(groupID string, userID string) error {
	_, err := db.c.Exec(`
		DELETE FROM conversation_members
		WHERE conversation_id = ? AND user_id = ?
	`, groupID, userID)
	if err != nil {
		return fmt.Errorf("errore rimozione membro: %w", err)
	}
	return nil
}

// UpdateGroupName aggiorna il nome di un gruppo
// Verifica che chi fa la richiesta sia membro del gruppo
func (db *appdbimpl) UpdateGroupName(groupID string, name string, userID string) error {

	// Verifichiamo che l'utente sia membro del gruppo
	var count int
	err := db.c.QueryRow(`
		SELECT COUNT(*) FROM conversation_members
		WHERE conversation_id = ? AND user_id = ?
	`, groupID, userID).Scan(&count)
	if err != nil || count == 0 {
		return fmt.Errorf("non sei membro di questo gruppo")
	}

	// Aggiorniamo il nome
	_, err = db.c.Exec(
		"UPDATE conversations SET name = ? WHERE id = ? AND is_group = 1",
		name, groupID,
	)
	if err != nil {
		return fmt.Errorf("errore aggiornamento nome gruppo: %w", err)
	}
	return nil
}

// UpdateGroupPhoto aggiorna la foto di un gruppo
// Verifica che chi fa la richiesta sia membro del gruppo
func (db *appdbimpl) UpdateGroupPhoto(groupID string, photoData []byte, userID string) error {

	// Verifichiamo che l'utente sia membro del gruppo
	var count int
	err := db.c.QueryRow(`
		SELECT COUNT(*) FROM conversation_members
		WHERE conversation_id = ? AND user_id = ?
	`, groupID, userID).Scan(&count)
	if err != nil || count == 0 {
		return fmt.Errorf("non sei membro di questo gruppo")
	}

	// Aggiorniamo la foto
	_, err = db.c.Exec(
		"UPDATE conversations SET photo = ? WHERE id = ? AND is_group = 1",
		photoData, groupID,
	)
	if err != nil {
		return fmt.Errorf("errore aggiornamento foto gruppo: %w", err)
	}
	return nil
}
