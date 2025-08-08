package initialize

import (
	"github.com/bawgitne/Streak/global"
	"github.com/bawgitne/Streak/pkg/logger"
)

func InitLogger() {
	global.Logger = logger.NewLogger(global.Config.Logger)
}
