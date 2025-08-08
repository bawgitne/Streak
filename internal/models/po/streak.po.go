package po

import (
	"time"

	"gorm.io/gorm"
)

type Streak struct {
	gorm.Model
	UserId                 int       `gorm:"column:user_id"`
	UserTwoId           int       `gorm:"column:user_two_id"`
	StreakDay              int       `gorm:"column:streak_day"`
	StreakPoint            int       `gorm:"column:streak_point"`
	CreatedAt              time.Time `gorm:"column:created_at"`
	UserInteractedAt       time.Time `gorm:"column:user_interacted_at"`
	UserTwoInteractedAt time.Time `gorm:"column:user_two_interacted_at"`
}

func (u *Streak) TableName() string {
	return "go_db_streak"
}

func (f *Streak) BeforeCreate(tx *gorm.DB) (err error) {
	if f.UserId > f.UserTwoId {
		f.UserId, f.UserTwoId = f.UserTwoId, f.UserId
	}
	return
}