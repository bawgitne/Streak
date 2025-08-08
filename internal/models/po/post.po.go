package po

import (
	"gorm.io/gorm"
)

type Post struct {
	gorm.Model
	Id     int `gorm:"column:id; uniqueIndex"`
	FacenookPostId string    `gorm:"column:username"`
	IsActive bool      `gorm:"column:is_active; type:boolean"`
}

func (u *Post) TableName() string {
	return "go_db_post"
}
