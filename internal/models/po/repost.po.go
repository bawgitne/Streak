package po

import (
	"time"

	"gorm.io/gorm"
)

type Repost struct {
	gorm.Model
	Id        int       `gorm:"column:id; uniqueIndex"`
	PostId    int    `gorm:"column:facebook_post_id"`
	UserId    int       `gorm:"column:user_id"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

func (u *Repost) TableName() string {
	return "go_db_repost"
}
