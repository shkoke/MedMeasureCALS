package models

// Department представляет отделение ЛПУ или метрологическое подразделение.
type Department struct {
	BaseModel
	Name      string `gorm:"not null;size:120;unique" json:"name"`
	Code      string `gorm:"not null;size:20;unique" json:"code"`
	Building  string `gorm:"size:100" json:"building"`
	Address   string `gorm:"size:180" json:"address"`
	HeadPhone string `gorm:"size:30" json:"head_phone"`
}
