package settings

import (
	"base-app-server/hooks/useLog"
	"fmt"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/mysql"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

// DB 全局 数据库
var db *gorm.DB

func InitMySql() error {
	DBEx, err := gorm.Open("mysql", fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8&parseTime=True&loc=Local",
		viper.GetString("mysql.user"),
		viper.GetString("mysql.password"),
		viper.GetString("mysql.host"),
		viper.GetString("mysql.port"),
		viper.GetString("mysql.db_name"),
	))

	if err != nil {
		useLog.Info("mysql init fail", zap.Error(err))
		return err
	}
	//示例赋值
	db = DBEx
	return nil
}

func MysqlClose() {
	_ = db.DB().Close()
}

// GetDB 供 handler、service 等获取数据库连接（做 CRUD 时使用）
func GetDB() *gorm.DB {
	return db
}
