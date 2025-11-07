package domain

import "time"

type Company struct {
	ID   uint64 `gorm:"primaryKey"`
	Name string `gorm:"unique;not null"`
}

type User struct {
	ID           uint64 `gorm:"primaryKey"`
	Name         string
	Email        string `gorm:"uniqueIndex"`
	PasswordHash string
	Role         string
	CompanyID    uint64
	IsActive     bool `gorm:"default:true"`
	CreatedAt    time.Time
}

type Request struct {
	ID          uint64 `gorm:"primaryKey"`
	RequestNo   string `gorm:"uniqueIndex"`
	ApplicantID uint64
	CompanyID   uint64

	// ✅ Tambahkan dua relasi ini:
	Applicant User    `gorm:"foreignKey:ApplicantID;references:ID"`
	Company   Company `gorm:"foreignKey:CompanyID;references:ID"`

	Title          string
	Description    string
	Amount         float64
	Currency       string
	PreApprovalRef string
	Status         string
	CurrentStep    int
	SubmittedAt    *time.Time
	FinalizedAt    *time.Time
	ArchivedAt     *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Steps          []ApprovalStep `gorm:"foreignKey:RequestID"`
}

type ApprovalStep struct {
	ID           uint64 `gorm:"primaryKey"`
	RequestID    uint64
	StepOrder    int
	ApproverRole string
	ApproverID   *uint64
	Decision     string
	DecisionAt   *time.Time
	Notes        string
}

type Attachment struct {
	ID         uint64 `gorm:"primaryKey"`
	RequestID  uint64
	FileName   string
	FilePath   string
	FileType   string
	UploadedBy uint64
	UploadedAt time.Time
}

type Comment struct {
	ID        uint64 `gorm:"primaryKey"`
	RequestID uint64
	UserID    uint64
	Body      string
	CreatedAt time.Time
}

type AuditLog struct {
	ID         uint64 `gorm:"primaryKey"`
	RequestID  uint64
	ActorID    uint64
	Action     string
	FromStatus string
	ToStatus   string
	MetaJSON   string `gorm:"type:nvarchar(max)"`
	CreatedAt  time.Time
}
