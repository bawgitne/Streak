package po

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Id             int       `gorm:"column:id; uniqueIndex"`
	FacebookUserId string    `gorm:"column:facebook_user_id"`
	DisplayName    string    `gorm:"column:display_name"`
	IsActive       bool      `gorm:"column:is_active; type:boolean"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
	PictureURL     string    `gorm:"column:pictureurl"`
	Email          string    `gorm:"column:email"`
}

func (u *User) TableName() string {
	return "go_db_user"
}
