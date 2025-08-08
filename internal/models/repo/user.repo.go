package repo

import (
	"github.com/bawgitne/Streak/global"
	"github.com/bawgitne/Streak/internal/models/po"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type UserRepository interface {
	UpsertUserByFacebookID(user *po.User) (*po.User, error)
	CreateStreak(friendship *po.Streak) error
}

type userRepo struct {
	db *gorm.DB
}

func NewUserRepository() UserRepository {
	return &userRepo{db: global.Mdb}
}

// UpsertUserByFacebookID tìm người dùng bằng Facebook ID, nếu không có thì tạo mới.
func (r *userRepo) UpsertUserByFacebookID(user *po.User) (*po.User, error) {
	// FirstOrCreate sẽ tìm bản ghi đầu tiên khớp điều kiện, nếu không thấy sẽ tạo mới với dữ liệu cung cấp.
	err := r.db.Where(po.User{FacebookUserId: user.FacebookUserId}).
		Assign(po.User{DisplayName: user.DisplayName, PictureURL: user.PictureURL, Email: user.Email}).
		FirstOrCreate(user).Error
	if err != nil {
		return nil, err
	}
	return user, nil
}

// CreateFriendship tạo một bản ghi quan hệ bạn bè.
func (r *userRepo) CreateStreak(streak *po.Streak) error {
	// OnConflict(clause.DoNothing) sẽ bỏ qua nếu bản ghi đã tồn tại (tránh lỗi khóa chính trùng lặp).
	err := r.db.Clauses(clause.OnConflict{DoNothing: true}).Create(streak).Error
	return err
}
