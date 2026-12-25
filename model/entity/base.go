package entity

type Base struct {
	ID        int64 `idType:"assign"`
	CreatedAt int64 `gorm:"autoCreateTime:false;default:unix_timestamp()"`                      //禁用gorm的默认时间, 需要搭配default
	UpdatedAt int64 `gorm:"autoCreateTime:false;autoUpdateTime:false;default:unix_timestamp()"` //禁用创建和更新使用gorm的默认时间
	DeletedAt int64
}
