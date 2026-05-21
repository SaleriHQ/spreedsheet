package collab

import (
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"spreadsheet/api/internal/config"
	"spreadsheet/api/internal/db"
	"spreadsheet/api/internal/model"
	"spreadsheet/api/internal/pkg/code"
	internaljwt "spreadsheet/api/internal/pkg/jwt"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		u, err := url.Parse(origin)
		if err != nil {
			return false
		}
		return strings.EqualFold(u.Host, r.Host)
	},
}

type Room struct {
	Clients    map[*Client]bool
	Broadcast  chan Message
	Register   chan *Client
	Unregister chan *Client
	mu         sync.RWMutex
}

type Client struct {
	ID     string
	UserID string
	Name   string
	Avatar string
	DocID  string
	Conn   *websocket.Conn
	Send   chan []byte
	Room   *Room
	Color  string
	Cursor *Cursor
}

type Cursor struct {
	RowID string `json:"rowId"`
	ColID string `json:"colId"`
}

type Message struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
	From    string      `json:"from"`
}

type Awareness struct {
	UserID string  `json:"userId"`
	Name   string  `json:"name"`
	Avatar string  `json:"avatar"`
	Cursor *Cursor `json:"cursor"`
	Color  string  `json:"color"`
}

var rooms = make(map[string]*Room)
var roomsMu sync.RWMutex

func GetOrCreateRoom(docID string) *Room {
	roomsMu.Lock()
	defer roomsMu.Unlock()

	if room, ok := rooms[docID]; ok {
		return room
	}

	room := &Room{
		Clients:    make(map[*Client]bool),
		Broadcast:  make(chan Message, 256),
		Register:   make(chan *Client),
		Unregister: make(chan *Client),
	}
	rooms[docID] = room

	go runRoom(room)

	return room
}

func runRoom(room *Room) {
	for {
		select {
		case client := <-room.Register:
			room.mu.Lock()
			room.Clients[client] = true
			room.mu.Unlock()

			msg := Message{
				Type:    "user_joined",
				Payload: client.UserID,
				From:    client.ID,
			}
			room.Broadcast <- msg

		case client := <-room.Unregister:
			room.mu.Lock()
			if _, ok := room.Clients[client]; ok {
				delete(room.Clients, client)
				close(client.Send)
			}
			room.mu.Unlock()

			msg := Message{
				Type:    "user_left",
				Payload: client.UserID,
				From:    client.ID,
			}
			room.Broadcast <- msg

		case message := <-room.Broadcast:
			data, err := json.Marshal(message)
			if err != nil {
				continue
			}

			room.mu.Lock()
			for client := range room.Clients {
				select {
				case client.Send <- data:
				default:
					close(client.Send)
					delete(room.Clients, client)
				}
			}
			room.mu.Unlock()
		}
	}
}

type CollabHandler struct {
	cfg *config.Config
}

func NewCollabHandler(cfg *config.Config) *CollabHandler {
	return &CollabHandler{cfg: cfg}
}

func (h *CollabHandler) HandleWebSocket(c *gin.Context) {
	docID := c.Param("docId")

	authHeader := c.GetHeader("Authorization")
	tokenString := ""
	if strings.HasPrefix(authHeader, "Bearer ") {
		tokenString = strings.TrimPrefix(authHeader, "Bearer ")
	}

	if tokenString == "" {
		c.JSON(401, gin.H{"code": code.CodeTokenInvalid, "message": "missing token"})
		return
	}

	claims, err := h.validateToken(tokenString)
	if err != nil {
		c.JSON(401, gin.H{"code": code.CodeTokenInvalid, "message": "invalid token"})
		return
	}

	if claims.Type != "access" {
		c.JSON(401, gin.H{"code": code.CodeTokenInvalid, "message": "token type must be access"})
		return
	}

	userID := claims.UserID

	var member model.DocMember
	if err := db.GetDB().Where("doc_id = ? AND user_id = ?", docID, userID).First(&member).Error; err != nil {
		c.JSON(403, gin.H{"code": code.CodeNoDocPermission, "message": "no document permission"})
		return
	}

	var user model.User
	db.GetDB().Where("id = ?", userID).First(&user)

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}

	client := &Client{
		ID:     uuid.New().String(),
		UserID: userID,
		Name:   user.Name,
		Avatar: user.Avatar,
		DocID:  docID,
		Conn:   conn,
		Send:   make(chan []byte, 256),
		Color:  "#" + uuid.New().String()[:6],
	}

	room := GetOrCreateRoom(docID)
	client.Room = room
	room.Register <- client

	go h.writePump(client)
	go h.readPump(client)
}

func (h *CollabHandler) validateToken(tokenString string) (*internaljwt.Claims, error) {
	return internaljwt.ValidateToken(tokenString, h.cfg)
}

func (h *CollabHandler) writePump(client *Client) {
	defer func() {
		client.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-client.Send:
			if !ok {
				client.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := client.Conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}
		}
	}
}

func (h *CollabHandler) readPump(client *Client) {
	defer func() {
		client.Room.Unregister <- client
		client.Conn.Close()
	}()

	for {
		_, messageBytes, err := client.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(messageBytes, &msg); err != nil {
			continue
		}

		msg.From = client.UserID

		switch msg.Type {
		case "update", "sync":
			client.Room.Broadcast <- msg

		case "awareness":
			if payload, ok := msg.Payload.(map[string]interface{}); ok {
				if cursor, ok := payload["cursor"].(map[string]interface{}); ok {
					client.Cursor = &Cursor{
						RowID: getString(cursor, "rowId"),
						ColID: getString(cursor, "colId"),
					}
				}
			}

			awareness := Awareness{
				UserID: client.UserID,
				Name:   client.Name,
				Avatar: client.Avatar,
				Cursor: client.Cursor,
				Color:  client.Color,
			}
			broadcastMsg := Message{
				Type:    "awareness",
				Payload: awareness,
				From:    client.UserID,
			}
			client.Room.Broadcast <- broadcastMsg

		default:
			client.Room.Broadcast <- msg
		}
	}
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func SaveCollabState(docID string, state []byte) error {
	var collabState model.DocCollabState
	err := db.GetDB().Where("doc_id = ?", docID).First(&collabState).Error
	if err != nil {
		collabState = model.DocCollabState{
			DocID: docID,
			State: state,
		}
		return db.GetDB().Create(&collabState).Error
	}

	return db.GetDB().Model(&collabState).Update("state", state).Error
}

func LoadCollabState(docID string) ([]byte, error) {
	var collabState model.DocCollabState
	err := db.GetDB().Where("doc_id = ?", docID).First(&collabState).Error
	if err != nil {
		return nil, nil
	}
	return collabState.State, nil
}
