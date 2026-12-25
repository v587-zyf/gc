package mysql

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
)

func resolveDB(txDB *gorm.DB) (*gorm.DB, error) {
	if txDB != nil {
		return txDB, nil
	}
	db := GetDB()
	if db == nil {
		return nil, errors.New("default db not initialized")
	}
	return db, nil
}

// SaveModel saves a model instance to the database. It requires the model to have a primary ID.
// It supports transactional databases through the txDB parameter.
func SaveModel[T any](m *T, txDB *gorm.DB) error {
	db, err := resolveDB(txDB)
	if err != nil {
		return err
	}
	if err := db.Save(m).Error; err != nil {
		return fmt.Errorf("failed to save model: %w", err)
	}
	return nil
}

// UpdateModel updates a model instance in the database. It requires the model to have a primary ID.
// It supports transactional databases through the txDB parameter.
func UpdateModel[T any](m *T, txDB *gorm.DB) error {
	db, err := resolveDB(txDB)
	if err != nil {
		return err
	}
	if err := db.Updates(m).Error; err != nil {
		return fmt.Errorf("failed to update model: %w", err)
	}
	return nil
}

// UpdateWhereModel updates a model instance based on a condition.
// It does not require the model to have a primary ID but uses the model's fields as conditions.
func UpdateWhereModel[T any](m *T) error {
	db, err := resolveDB(nil)
	if err != nil {
		return err
	}
	if err := db.Model(m).Updates(m).Error; err != nil {
		return fmt.Errorf("failed to update model by conditions: %w", err)
	}
	return nil
}

// CreateModel creates a new model instance in the database.
// It does not require the model to have a primary ID.
func CreateModel[T any](m *T, txDB *gorm.DB) error {
	db, err := resolveDB(txDB)
	if err != nil {
		return err
	}
	if err := db.Create(m).Error; err != nil {
		return fmt.Errorf("failed to create model: %w", err)
	}
	return nil
}

// CreateManyModel creates multiple model instances in the database.
func CreateManyModel[T any](m *[]T, txDB *gorm.DB) error {
	db, err := resolveDB(txDB)
	if err != nil {
		return err
	}
	if err := db.Create(m).Error; err != nil {
		return fmt.Errorf("failed to create multiple models: %w", err)
	}
	return nil
}

// LoadModel loads a model instance by its primary ID.
func LoadModel[T any](m *T) error {
	db, err := resolveDB(nil)
	if err != nil {
		return err
	}
	if err := db.First(m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("record not found")
		}
		return fmt.Errorf("failed to load model: %w", err)
	}
	return nil
}

// SoftDeleteModel soft-deletes a model instance from the database.
// It requires the model to have a primary ID.
func SoftDeleteModel[T any](m *T, txDB *gorm.DB) error {
	db, err := resolveDB(txDB)
	if err != nil {
		return err
	}
	if err := db.Delete(m).Error; err != nil {
		return fmt.Errorf("failed to soft-delete model: %w", err)
	}
	return nil
}

// MustDeleteModel permanently deletes a model instance from the database.
// It requires the model to have a primary ID.
func MustDeleteModel[T any](m *T, txDB *gorm.DB) error {
	db, err := resolveDB(txDB)
	if err != nil {
		return err
	}
	if err := db.Unscoped().Delete(m).Error; err != nil {
		return fmt.Errorf("failed to delete model: %w", err)
	}
	return nil
}
