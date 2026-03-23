package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserRegisteredData struct {
	UserID    uuid.UUID `json:"user_id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type UserUpdatedData struct {
	UserID    uuid.UUID `json:"user_id"`
	Email     string    `json:"email"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	Role      string    `json:"role"`
	UpdatedAt time.Time `json:"updated_at"`
}

type BraceletLinkedData struct {
	BraceletID uuid.UUID `json:"bracelet_id"`
	UserID     uuid.UUID `json:"user_id"`
	NFCTag     string    `json:"nfc_tag"`
	LinkedAt   time.Time `json:"linked_at"`
}

type BraceletUnlinkedData struct {
	BraceletID uuid.UUID `json:"bracelet_id"`
	UserID     uuid.UUID `json:"user_id"`
	NFCTag     string    `json:"nfc_tag"`
	UnlinkedAt time.Time `json:"unlinked_at"`
}

type NFCScannedData struct {
	NFCTag    string    `json:"nfc_tag"`
	ScannerID uuid.UUID `json:"scanner_id"`
	OwnerID   uuid.UUID `json:"owner_id"`
	ScannedAt time.Time `json:"scanned_at"`
	EventID   uuid.UUID `json:"event_id,omitempty"`
}

type ConnectionRequestedData struct {
	ConnectionID uuid.UUID `json:"connection_id"`
	RequesterID  uuid.UUID `json:"requester_id"`
	TargetID     uuid.UUID `json:"target_id"`
	RequestedAt  time.Time `json:"requested_at"`
}

type ConnectionAcceptedData struct {
	ConnectionID uuid.UUID `json:"connection_id"`
	RequesterID  uuid.UUID `json:"requester_id"`
	TargetID     uuid.UUID `json:"target_id"`
	AcceptedAt   time.Time `json:"accepted_at"`
}

type ConnectionRejectedData struct {
	ConnectionID uuid.UUID `json:"connection_id"`
	RequesterID  uuid.UUID `json:"requester_id"`
	TargetID     uuid.UUID `json:"target_id"`
	RejectedAt   time.Time `json:"rejected_at"`
}

type ConnectionCreatedData struct {
	ConnectionID uuid.UUID `json:"connection_id"`
	UserAID      uuid.UUID `json:"user_a_id"`
	UserBID      uuid.UUID `json:"user_b_id"`
	Method       string    `json:"method"`
	CreatedAt    time.Time `json:"created_at"`
	EventID      uuid.UUID `json:"event_id,omitempty"`
}

type EventCreatedData struct {
	EventID     uuid.UUID `json:"event_id"`
	OrganizerID uuid.UUID `json:"organizer_id"`
	Name        string    `json:"name"`
	StartDate   time.Time `json:"start_date"`
	EndDate     time.Time `json:"end_date"`
	CreatedAt   time.Time `json:"created_at"`
}

type ParticipantJoinedData struct {
	EventID      uuid.UUID `json:"event_id"`
	UserID       uuid.UUID `json:"user_id"`
	BraceletID   uuid.UUID `json:"bracelet_id,omitempty"`
	JoinedAt     time.Time `json:"joined_at"`
}
