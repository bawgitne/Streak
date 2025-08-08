package service

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/bawgitne/Streak/global"
	"github.com/bawgitne/Streak/internal/models/po"
	"github.com/bawgitne/Streak/internal/models/repo"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

// --- Các struct để phân tích JSON từ Facebook ---

type FacebookAccessTokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   int    `json:"expires_in"`
}

type FacebookUserResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Picture struct {
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
	} `json:"picture"`
}

type FacebookFriendsResponse struct {
	Data []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"data"`
}

// --- Interface và Struct của Service ---

type UserService interface {
	AuthenticateWithFacebook(code string) (string, error)
}

type userService struct {
	userRepo repo.UserRepository
	// Định nghĩa các biến cần thiết cho việc gọi API
	fbAppID     string
	fbAppSecret string
	jwtSecret   []byte
}

// NewUserService: Hàm khởi tạo đã được sửa lại để nhận dependency từ bên ngoài.
func NewUserService(userRepo repo.UserRepository) UserService {
	return &userService{
		userRepo:    userRepo,
		fbAppID:     global.Config.Facebook.AppID,     // Lấy từ file config global
		fbAppSecret: global.Config.Facebook.AppSecret, // Lấy từ file config global
		jwtSecret:   []byte(global.Config.JWT.Secret), // Lấy từ file config global
	}
}

// AuthenticateWithFacebook: Luồng chính đã được sửa lỗi logic.
func (s *userService) AuthenticateWithFacebook(code string) (string, error) {
	// 1. Đổi code lấy access token
	accessToken, err := s.exchangeCodeForToken(code)
	if err != nil {
		global.Logger.Error("failed to exchange code for token", zap.Error(err))
		return "", err
	}

	// 2. Dùng access token lấy thông tin người dùng
	fbUser, err := s.getUserInfoFromFacebook(accessToken)
	if err != nil {
		global.Logger.Error("failed to get user info from Facebook", zap.Error(err))
		return "", err
	}

	// 3. Lưu thông tin người dùng vào DB (Upsert)
	// Hàm Upsert sẽ trả về bản ghi user hoàn chỉnh, bao gồm cả ID (UUID) nội bộ
	ourUser, err := s.userRepo.UpsertUserByFacebookID(fbUser)
	if err != nil {
		global.Logger.Error("failed to upsert user info", zap.Error(err))
		return "", err // Sửa lỗi: Trả về chuỗi rỗng khi có lỗi
	}

	// 4. Lấy danh sách bạn bè từ Facebook
	fbFriends, err := s.getFriendsFromFacebook(accessToken)
	if err != nil {
		global.Logger.Warn("failed to get friends from Facebook, skipping friendship creation", zap.Error(err))
	} else {
		// 5. Lưu quan hệ bạn bè vào DB
		for _, fbFriendData := range fbFriends {
			// **Sửa lỗi logic quan trọng**: Phải Upsert cả người bạn để lấy ID nội bộ của họ
			friendToUpsert := &po.User{
				FacebookUserId: fbFriendData.ID,
				DisplayName:    fbFriendData.Name,
			}
			ourFriend, err := s.userRepo.UpsertUserByFacebookID(friendToUpsert)
			if err != nil {
				global.Logger.Error("failed to upsert friend info, skipping one friendship", zap.String("friend_fb_id", fbFriendData.ID), zap.Error(err))
				continue // Bỏ qua nếu không upsert được người bạn này
			}

			// Tạo bản ghi tình bạn với các ID (UUID) chính xác từ DB của chúng ta
			friendship := &po.Streak{
				UserId: ourUser.ID,
				UserTwoId: ourFriend.ID,
			}
			// Gọi hàm repo đúng
			if err := s.userRepo.CreateFriendship(friendship); err != nil {
				global.Logger.Error("failed to create friendship", zap.Error(err))
			}
		}
	}

	// 6. Tạo JWT để trả về cho client
	tokenString, err := s.createJWT(ourUser.ID.String())
	if err != nil {
		global.Logger.Error("failed to create JWT", zap.Error(err))
		return "", err
	}

	return tokenString, nil
}

// --- Các hàm Helper được viết thêm ---

// exchangeCodeForToken: Gửi yêu cầu đến Facebook để đổi code lấy access token.
func (s *userService) exchangeCodeForToken(code string) (string, error) {
	url := fmt.Sprintf("https://graph.facebook.com/v18.0/oauth/access_token?client_id=%s&redirect_uri=%s&client_secret=%s&code=%s",
		s.fbAppID,
		global.Config.Facebook.RedirectURI, // Cần thêm redirect_uri vào config
		s.fbAppSecret,
		code,
	)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("facebook API error: %s", string(body))
	}

	var tokenResp FacebookAccessTokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return "", err
	}

	return tokenResp.AccessToken, nil
}

// getUserInfoFromFacebook: Dùng access token để lấy thông tin người dùng.
func (s *userService) getUserInfoFromFacebook(accessToken string) (*po.User, error) {
	url := fmt.Sprintf("https://graph.facebook.com/me?fields=id,name,email,picture.type(large)&access_token=%s", accessToken)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("facebook API error: %s", string(body))
	}

	var fbUserResp FacebookUserResponse
	if err := json.Unmarshal(body, &fbUserResp); err != nil {
		return nil, err
	}

	// Chuyển đổi từ struct response của Facebook sang struct PO của chúng ta
	user := &po.User{
		FacebookUserId: fbUserResp.ID,
		DisplayName:    fbUserResp.Name,
		Email:          fbUserResp.Email,
		PictureURL:     fbUserResp.Picture.Data.URL,
	}

	return user, nil
}

// getFriendsFromFacebook: Dùng access token để lấy danh sách bạn bè.
func (s *userService) getFriendsFromFacebook(accessToken string) ([]struct{ID string; Name string}, error) {
	url := fmt.Sprintf("https://graph.facebook.com/me/friends?access_token=%s", accessToken)
	
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("facebook API error: %s", string(body))
	}

	var fbFriendsResp FacebookFriendsResponse
	if err := json.Unmarshal(body, &fbFriendsResp); err != nil {
		return nil, err
	}

	return fbFriendsResp.Data, nil
}

// createJWT: Tạo một JSON Web Token cho người dùng.
func (s *userService) createJWT(userID string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID, // Subject (chủ thể) của token là ID người dùng
		"exp": time.Now().Add(time.Hour * 72).Unix(), // Thời gian hết hạn
		"iat": time.Now().Unix(), // Thời gian phát hành
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	
	tokenString, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}