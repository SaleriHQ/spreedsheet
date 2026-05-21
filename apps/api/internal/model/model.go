package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type User struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	Email     string    `gorm:"uniqueIndex;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-"`
	Name      string    `gorm:"not null" json:"name"`
	Avatar    string    `json:"avatar"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = uuid.New().String()
	}
	return nil
}

type Document struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	OwnerID   string    `gorm:"type:uuid;not null" json:"owner_id"`
	Name      string    `gorm:"not null" json:"name"`
	Icon      string    `json:"icon"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (d *Document) BeforeCreate(tx *gorm.DB) error {
	if d.ID == "" {
		d.ID = uuid.New().String()
	}
	return nil
}

type DocMember struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	DocID     string    `gorm:"type:uuid;not null;uniqueIndex:idx_doc_user" json:"doc_id"`
	UserID    string    `gorm:"type:uuid;not null;uniqueIndex:idx_doc_user" json:"user_id"`
	Role      string    `gorm:"not null" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (m *DocMember) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.New().String()
	}
	return nil
}

type Column struct {
	ID           string      `json:"id"`
	Name         string      `json:"name"`
	Type         string      `json:"type"`
	Width        int         `json:"width"`
	Frozen       bool        `json:"frozen"`
	Formula      string      `json:"formula"`
	Options      []string    `json:"options"`
	DefaultValue interface{} `json:"defaultValue"`
}

type Columns []Column

func (c Columns) Value() (driver.Value, error) {
	if c == nil {
		return []byte("[]"), nil
	}
	b, err := json.Marshal(c)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (c *Columns) Scan(value interface{}) error {
	if value == nil {
		*c = Columns{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("unsupported Scan type for Columns: %T", value)
	}

	if len(bytes) == 0 {
		*c = Columns{}
		return nil
	}

	var cols []Column
	if err := json.Unmarshal(bytes, &cols); err != nil {
		return err
	}
	*c = Columns(cols)
	return nil
}

type JSONMap map[string]interface{}

func (m JSONMap) Value() (driver.Value, error) {
	if m == nil {
		return []byte("{}"), nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (m *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*m = JSONMap{}
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("unsupported Scan type for JSONMap: %T", value)
	}

	if len(bytes) == 0 {
		*m = JSONMap{}
		return nil
	}

	var mm map[string]interface{}
	if err := json.Unmarshal(bytes, &mm); err != nil {
		return err
	}
	*m = JSONMap(mm)
	return nil
}

type Table struct {
	ID         string    `gorm:"type:uuid;primaryKey" json:"id"`
	DocID      string    `gorm:"type:uuid;not null" json:"doc_id"`
	Name       string    `gorm:"not null" json:"name"`
	Columns    Columns   `gorm:"type:jsonb;default:'[]'" json:"columns"`
	FrozenRows int       `gorm:"default:0" json:"frozen_rows"`
	FrozenCols int       `gorm:"default:0" json:"frozen_cols"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (t *Table) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	return nil
}

type Row struct {
	ID        string                 `gorm:"type:uuid;primaryKey" json:"id"`
	TableID   string                 `gorm:"type:uuid;not null" json:"table_id"`
	Data      JSONMap                `gorm:"type:jsonb;default:'{}'" json:"data"`
	CreatedBy string                 `gorm:"type:uuid;not null" json:"created_by"`
	CreatedAt time.Time             `json:"created_at"`
	UpdatedAt time.Time             `json:"updated_at"`
}

func (r *Row) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.New().String()
	}
	return nil
}

type Operation struct {
	ID        string                 `gorm:"type:uuid;primaryKey" json:"id"`
	TableID   string                 `gorm:"type:uuid;not null" json:"table_id"`
	UserID    string                 `gorm:"type:uuid;not null" json:"user_id"`
	Type      string                 `gorm:"not null" json:"type"`
	Payload   JSONMap                `gorm:"type:jsonb;default:'{}'" json:"payload"`
	CreatedAt time.Time             `json:"created_at"`
}

func (o *Operation) BeforeCreate(tx *gorm.DB) error {
	if o.ID == "" {
		o.ID = uuid.New().String()
	}
	return nil
}

type DocCollabState struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	DocID     string    `gorm:"uniqueIndex;not null" json:"doc_id"`
	State     []byte    `gorm:"type:bytea" json:"state"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (c *DocCollabState) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.New().String()
	}
	return nil
}
