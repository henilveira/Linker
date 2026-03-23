package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Bracelet struct {
	ID       uuid.UUID  `json:"id"`
	NFCUID   string     `json:"nfc_uid"`
	OTPCode  string     `json:"otp_code"`
	UserID   *uuid.UUID `json:"user_id,omitempty"`
	EventID  *uuid.UUID `json:"event_id,omitempty"`
	LinkedAt *time.Time `json:"linked_at,omitempty"`
	Status   string     `json:"status"` // available, linked, deactivated
}

type LinkBraceletInput struct {
	OTPCode string    `json:"otp_code"`
	EventID uuid.UUID `json:"event_id"`
}

type NFCScanInput struct {
	ScannedBraceletID string   `json:"scanned_bracelet_id"`
	SelectedLinks     []string `json:"selected_links"`
}

type CreateBraceletInput struct {
	NFCUID  string    `json:"nfc_uid"`
	OTPCode string    `json:"otp_code"`
	EventID uuid.UUID `json:"event_id"`
}

type BraceletRepository interface {
	GetByID(ctx context.Context, id uuid.UUID) (*Bracelet, error)
	GetByNFCUID(ctx context.Context, nfcUID string) (*Bracelet, error)
	GetByOTP(ctx context.Context, otpCode string, eventID uuid.UUID) (*Bracelet, error)
	Link(ctx context.Context, braceletID, userID, eventID uuid.UUID) error
	Unlink(ctx context.Context, braceletID uuid.UUID) error
	Create(ctx context.Context, nfcUID, otpCode string, eventID uuid.UUID) (*Bracelet, error)
}
