package entities

import (
	"time"

	"golang.org/x/crypto/bcrypt"
)

// User represents a user in the Imperial Fleet system
type User struct {
	ID           uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Email        string    `json:"email" gorm:"uniqueIndex;not null;size:255" validate:"required,email"`
	PasswordHash string    `json:"-" gorm:"column:password_hash;not null;size:255"`
	Name         string    `json:"name" gorm:"not null;size:255" validate:"required,min=1,max=255"`
	Rank         string    `json:"rank" gorm:"size:100" validate:"omitempty,max=100"`
	IsActive     bool      `json:"is_active" gorm:"default:true"`
	CreatedAt    time.Time `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt    time.Time `json:"updated_at" gorm:"autoUpdateTime"`

	// Relationships
	CreatedSpaceships []Spaceship `json:"created_spaceships,omitempty" gorm:"foreignKey:CreatedBy"`
	UpdatedSpaceships []Spaceship `json:"updated_spaceships,omitempty" gorm:"foreignKey:UpdatedBy"`
}

// TableName returns the table name for the User entity
func (User) TableName() string {
	return "users"
}

// UserRank represents valid user ranks
type UserRank string

const (
	RankTrooper      UserRank = "Trooper"
	RankSergeant     UserRank = "Sergeant"
	RankLieutenant   UserRank = "Lieutenant"
	RankCaptain      UserRank = "Captain"
	RankMajor        UserRank = "Major"
	RankColonel      UserRank = "Colonel"
	RankGeneral      UserRank = "General"
	RankAdmiral      UserRank = "Admiral"
	RankGrandAdmiral UserRank = "Grand Admiral"
	RankDarkLord     UserRank = "Dark Lord"
	RankEmperor      UserRank = "Emperor"
)

// IsValidRank checks if the rank is valid
func IsValidRank(rank string) bool {
	switch UserRank(rank) {
	case RankTrooper, RankSergeant, RankLieutenant, RankCaptain, RankMajor,
		RankColonel, RankGeneral, RankAdmiral, RankGrandAdmiral, RankDarkLord, RankEmperor:
		return true
	default:
		return false
	}
}

// GetValidRanks returns all valid ranks
func GetValidRanks() []string {
	return []string{
		string(RankTrooper),
		string(RankSergeant),
		string(RankLieutenant),
		string(RankCaptain),
		string(RankMajor),
		string(RankColonel),
		string(RankGeneral),
		string(RankAdmiral),
		string(RankGrandAdmiral),
		string(RankDarkLord),
		string(RankEmperor),
	}
}

// SetPassword hashes and sets the user's password
func (u *User) SetPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hashedPassword)
	return nil
}

// CheckPassword verifies if the provided password matches the user's password
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

// UserResponse represents the user data returned in API responses
type UserResponse struct {
	ID        uint      `json:"id"`
	Email     string    `json:"email"`
	Name      string    `json:"name"`
	Rank      string    `json:"rank"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ToResponse converts User to UserResponse
func (u *User) ToResponse() *UserResponse {
	return &UserResponse{
		ID:        u.ID,
		Email:     u.Email,
		Name:      u.Name,
		Rank:      u.Rank,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}

// UserCreateRequest represents the request to create a new user
type UserCreateRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=100"`
	Name     string `json:"name" validate:"required,min=1,max=255"`
	Rank     string `json:"rank" validate:"omitempty,max=100"`
}

// ToEntity converts UserCreateRequest to User entity
func (ucr *UserCreateRequest) ToEntity() (*User, error) {
	user := &User{
		Email:    ucr.Email,
		Name:     ucr.Name,
		Rank:     ucr.Rank,
		IsActive: true,
	}

	if err := user.SetPassword(ucr.Password); err != nil {
		return nil, err
	}

	return user, nil
}

// UserUpdateRequest represents the request to update a user
type UserUpdateRequest struct {
	Name     string `json:"name" validate:"omitempty,min=1,max=255"`
	Rank     string `json:"rank" validate:"omitempty,max=100"`
	IsActive *bool  `json:"is_active" validate:"omitempty"`
}

// UserLoginRequest represents the login request
type UserLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// UserLoginResponse represents the login response
type UserLoginResponse struct {
	AccessToken  string        `json:"access_token"`
	TokenType    string        `json:"token_type"`
	ExpiresIn    int           `json:"expires_in"`
	RefreshToken string        `json:"refresh_token,omitempty"`
	User         *UserResponse `json:"user"`
}

// CanManageSpaceships checks if user has permission to manage spaceships
func (u *User) CanManageSpaceships() bool {
	// Only active users can manage spaceships
	if !u.IsActive {
		return false
	}

	// All ranks can manage spaceships for now
	// In a more complex system, you might restrict based on rank
	return true
}

// CanDeleteSpaceships checks if user has permission to delete spaceships
func (u *User) CanDeleteSpaceships() bool {
	// Only higher ranks can delete spaceships
	switch UserRank(u.Rank) {
	case RankColonel, RankGeneral, RankAdmiral, RankGrandAdmiral, RankDarkLord, RankEmperor:
		return u.IsActive
	default:
		return false
	}
}

// IsHighRank checks if user has a high rank
func (u *User) IsHighRank() bool {
	switch UserRank(u.Rank) {
	case RankGeneral, RankAdmiral, RankGrandAdmiral, RankDarkLord, RankEmperor:
		return true
	default:
		return false
	}
}
