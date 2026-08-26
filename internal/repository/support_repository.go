package repository

import (
	"errors"
	"fmt"
	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gridpermit/internal/model"
	"time"
)

// 仓储层哨兵错误。
var (
	ErrNotFound  = errors.New("not found")
	ErrDuplicate = errors.New("duplicate record")
)

// OperatorCertificationRepository 人员资质仓储。
type OperatorCertificationRepository struct {
	db *gorm.DB
}

// NewOperatorCertificationRepository 构造人员资质仓储。
func NewOperatorCertificationRepository(db *gorm.DB) *OperatorCertificationRepository {
	return &OperatorCertificationRepository{db: db}
}

// Create 创建资质。
func (r *OperatorCertificationRepository) Create(c *model.OperatorCertification) error {
	return r.CreateTx(r.db, c)
}

func (r *OperatorCertificationRepository) CreateTx(tx *gorm.DB, c *model.OperatorCertification) error {
	if err := tx.Create(c).Error; err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return ErrDuplicate
		}
		return fmt.Errorf("create worker certification: %w", err)
	}
	return nil
}

// FindByIDForUpdate serializes competing certification review decisions.
func (r *OperatorCertificationRepository) FindByIDForUpdate(tx *gorm.DB, id uint64) (*model.OperatorCertification, error) {
	var c model.OperatorCertification
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&c, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find worker certification for update: %w", err)
	}
	return &c, nil
}

// FindByID 按 ID 查询资质。
func (r *OperatorCertificationRepository) FindByID(id uint64) (*model.OperatorCertification, error) {
	var c model.OperatorCertification
	if err := r.db.First(&c, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find worker certification by id: %w", err)
	}
	return &c, nil
}

// List 分页查询资质，支持状态/过期筛选。
func (r *OperatorCertificationRepository) List(page, pageSize int, status string, expiring bool) ([]model.OperatorCertification, int64, error) {
	var list []model.OperatorCertification
	var total int64
	q := r.db.Model(&model.OperatorCertification{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if expiring {
		q = q.Where("valid_until IS NOT NULL AND valid_until <= ?", time.Now().AddDate(0, 1, 0))
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count certifications: %w", err)
	}
	if err := q.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("list certifications: %w", err)
	}
	return list, total, nil
}

// ListByUser 查询某用户的资质。
func (r *OperatorCertificationRepository) ListByUser(userID uint64) ([]model.OperatorCertification, error) {
	var list []model.OperatorCertification
	if err := r.db.Where("user_id = ?", userID).Order("id DESC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("list certifications by user: %w", err)
	}
	return list, nil
}

// Update 更新资质。
func (r *OperatorCertificationRepository) Update(c *model.OperatorCertification) error {
	return r.UpdateTx(r.db, c)
}

func (r *OperatorCertificationRepository) UpdateTx(tx *gorm.DB, c *model.OperatorCertification) error {
	if err := tx.Save(c).Error; err != nil {
		return fmt.Errorf("update worker certification: %w", err)
	}
	return nil
}

// ExpiringSoon 即将过期资质。
func (r *OperatorCertificationRepository) ExpiringSoon() ([]model.OperatorCertification, error) {
	var list []model.OperatorCertification
	from := time.Now()
	to := time.Now().AddDate(0, 1, 0)
	if err := r.db.Where("valid_until IS NOT NULL AND valid_until >= ? AND valid_until <= ?", from, to).
		Order("valid_until ASC").Find(&list).Error; err != nil {
		return nil, fmt.Errorf("list expiring certifications: %w", err)
	}
	return list, nil
}

// UserRepository 用户仓储。
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository 构造用户仓储。
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create 创建用户。
func (r *UserRepository) Create(u *model.User) error {
	if err := r.db.Create(u).Error; err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

// FindByID 按 ID 查询用户。
func (r *UserRepository) FindByID(id uint64) (*model.User, error) {
	var u model.User
	if err := r.db.First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find user by id: %w", err)
	}
	return &u, nil
}

// FindByPhone 按手机号查询用户。
func (r *UserRepository) FindByPhone(phone string) (*model.User, error) {
	var u model.User
	if err := r.db.Where("phone = ?", phone).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("find user by phone: %w", err)
	}
	return &u, nil
}

// Update 更新用户。
func (r *UserRepository) Update(u *model.User) error {
	if err := r.db.Save(u).Error; err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	return nil
}

// List 分页查询用户。
func (r *UserRepository) List(page, pageSize int) ([]model.User, int64, error) {
	var list []model.User
	var total int64
	q := r.db.Model(&model.User{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count users: %w", err)
	}
	if err := q.Order("id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("list users: %w", err)
	}
	return list, total, nil
}
