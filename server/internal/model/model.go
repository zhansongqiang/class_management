package model

import (
	"time"

	"gorm.io/gorm"
)

// Organization 单位信息
type Organization struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	SchoolName  string    `gorm:"size:100;not null" json:"school_name"`
	Address     string    `gorm:"size:255" json:"address"`
	Phone       string    `gorm:"size:20" json:"phone"`
	Logo        string    `gorm:"size:255" json:"logo"`
	Description string    `gorm:"type:text" json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Role 用户角色枚举
type Role string

const (
	RoleAdmin     Role = "admin"     // 管理员
	RolePrincipal Role = "principal" // 校级领导
	RoleLeader    Role = "leader"    // 年级组长
	RoleTeacher   Role = "teacher"   // 班主任
	RoleScorer    Role = "scorer"    // 评分员
)

// User 用户表
type User struct {
	ID            uint           `gorm:"primaryKey" json:"id"`
	Username      string         `gorm:"uniqueIndex;size:50;not null" json:"username"`
	Password      string         `gorm:"size:255;not null" json:"-"`
	Name          string         `gorm:"size:50;not null" json:"name"`
	Role          Role           `gorm:"size:20;not null;default:'scorer'" json:"role"`
	Phone         string         `gorm:"size:20" json:"phone"`
	Avatar        string         `gorm:"size:255" json:"avatar"`
	IsActive      bool           `gorm:"default:true" json:"is_active"`
	MustChangePwd bool           `gorm:"default:true" json:"must_change_pwd"` // 是否需要修改密码
	GradeID       *uint          `json:"grade_id"`                            // 关联年级（年级组长用）
	ClassID       *uint          `json:"class_id"`                            // 关联班级（班主任用）
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// Grade 年级表
type Grade struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	Name      string         `gorm:"size:20;not null" json:"name"`      // 如：一年级、二年级
	Level     int            `gorm:"not null" json:"level"`             // 年级序号 1-9
	LeaderID  *uint          `json:"leader_id"`                         // 年级组长ID
	Leader    *User          `gorm:"foreignKey:LeaderID" json:"leader"` // 年级组长
	Classes   []Class        `gorm:"foreignKey:GradeID" json:"classes"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// Class 班级表
type Class struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:50;not null" json:"name"`      // 如：一年级1班
	GradeID     uint           `gorm:"not null;index" json:"grade_id"`
	Grade       *Grade         `gorm:"foreignKey:GradeID" json:"grade"`
	TeacherID   *uint          `json:"teacher_id"`                          // 班主任ID
	Teacher     *User          `gorm:"foreignKey:TeacherID" json:"teacher"` // 班主任
	StudentCount int           `gorm:"default:0" json:"student_count"`      // 学生人数
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// Student 学生表
type Student struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Name         string         `gorm:"size:50;not null" json:"name"`
	Gender       string         `gorm:"size:2" json:"gender"` // 男/女
	StudentNo    string         `gorm:"size:30;index" json:"student_no"` // 学号
	ClassID      uint           `gorm:"not null;index" json:"class_id"`
	Class        *Class         `gorm:"foreignKey:ClassID" json:"class"`
	BirthDate    *time.Time     `json:"birth_date"`
	Phone        string         `gorm:"size:20" json:"phone"`
	ParentPhone  string         `gorm:"size:20" json:"parent_phone"`
	Address      string         `gorm:"size:255" json:"address"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// ScoreCategory 评分类别（固定/不固定项目）
type ScoreCategory struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	Name        string         `gorm:"size:50;not null" json:"name"`        // 类别名称
	Code        string         `gorm:"size:30;uniqueIndex;not null" json:"code"` // 唯一编码
	IsFixed     bool           `gorm:"default:false" json:"is_fixed"`       // 是否固定项目
	Description string         `gorm:"size:255" json:"description"`
	MaxScore    float64        `gorm:"default:100" json:"max_score"`        // 满分
	SortOrder   int            `gorm:"default:0" json:"sort_order"`         // 排序
	IsActive    bool           `gorm:"default:true" json:"is_active"`
	Items       []ScoreItem    `gorm:"foreignKey:CategoryID" json:"items"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// ScoreItem 评分细项
type ScoreItem struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	CategoryID   uint           `gorm:"not null;index" json:"category_id"`
	Category     *ScoreCategory `gorm:"foreignKey:CategoryID" json:"category"`
	Name         string         `gorm:"size:50;not null" json:"name"`      // 细项名称
	MaxScore     float64        `gorm:"not null" json:"max_score"`         // 该项满分
	SortOrder    int            `gorm:"default:0" json:"sort_order"`
	IsActive     bool           `gorm:"default:true" json:"is_active"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// ScoreRecord 评分记录
type ScoreRecord struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	ClassID      uint           `gorm:"not null;index" json:"class_id"`
	Class        *Class         `gorm:"foreignKey:ClassID" json:"class"`
	CategoryID   uint           `gorm:"not null;index" json:"category_id"`
	Category     *ScoreCategory `gorm:"foreignKey:CategoryID" json:"category"`
	ItemID       *uint          `json:"item_id"`                             // 可选的细项ID
	Item         *ScoreItem     `gorm:"foreignKey:ItemID" json:"item"`
	ScorerID     uint           `gorm:"not null;index" json:"scorer_id"`     // 评分人ID
	Scorer       *User          `gorm:"foreignKey:ScorerID" json:"scorer"`
	Score        float64        `gorm:"not null" json:"score"`               // 得分
	MaxScore     float64        `gorm:"not null" json:"max_score"`           // 满分
	Reason       string         `gorm:"size:255" json:"reason"`              // 评分原因/说明
	PhotoURL     string         `gorm:"size:255" json:"photo_url"`           // 照片URL
	ScoreDate    time.Time      `gorm:"not null;index" json:"score_date"`    // 评分日期
	WeekNumber   int            `gorm:"not null;index;default:1" json:"week_number"`   // 第几周
	Month        int            `gorm:"index;default:1" json:"month"`         // 月份
	Year         int            `gorm:"index;default:2025" json:"year"`       // 学年
	Semester     string         `gorm:"size:20;not null;index" json:"semester"` // 学期 如: 2024-2025-1
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// AwardRule 评奖规则
type AwardRule struct {
	ID             uint           `gorm:"primaryKey" json:"id"`
	Name           string         `gorm:"size:50;not null" json:"name"`         // 规则名称
	AwardType      string         `gorm:"size:20;not null" json:"award_type"`   // 文明班/双优班
	GradeLevel     string         `gorm:"size:20" json:"grade_level"`           // 适用年级（空=全部）
	MinScore       float64        `json:"min_score"`                            // 最低分数
	MaxRank        int            `json:"max_rank"`                             // 最大排名
	ScoreRatio     float64        `gorm:"default:1.0" json:"score_ratio"`       // 分值占比
	Semester       string         `gorm:"size:20" json:"semester"`              // 适用学期
	Description    string         `gorm:"size:255" json:"description"`          // 规则说明
	IsActive       bool           `gorm:"default:true" json:"is_active"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"index" json:"-"`
}

// ClassAward 班级获奖记录
type ClassAward struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	ClassID      uint           `gorm:"not null;index" json:"class_id"`
	Class        *Class         `gorm:"foreignKey:ClassID" json:"class"`
	AwardType    string         `gorm:"size:20;not null" json:"award_type"` // 文明班/双优班
	WeekNumber   int            `gorm:"not null;index" json:"week_number"`
	Semester     string         `gorm:"size:20;not null;index" json:"semester"`
	TotalScore   float64        `json:"total_score"`
	Rank         int            `json:"rank"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// Semester 学期配置
type Semester struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	Name       string         `gorm:"size:50;not null;uniqueIndex" json:"name"` // 如: 2024-2025学年第一学期
	Code       string         `gorm:"size:20;not null;uniqueIndex" json:"code"` // 如: 2024-2025-1
	StartDate  time.Time      `json:"start_date"`
	EndDate    time.Time      `json:"end_date"`
	IsActive   bool           `gorm:"default:false" json:"is_active"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

// SystemLog 系统日志
type SystemLog struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	UserID    *uint          `json:"user_id"`
	Username  string         `gorm:"size:50" json:"username"`
	Action    string         `gorm:"size:50;not null" json:"action"`
	Module    string         `gorm:"size:50" json:"module"`
	Detail    string         `gorm:"type:text" json:"detail"`
	IP        string         `gorm:"size:50" json:"ip"`
	CreatedAt time.Time      `json:"created_at"`
}
