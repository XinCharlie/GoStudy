package Task3

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Account 账户表模型
type Account struct {
	ID      uint    `gorm:"primaryKey" json:"id"`
	Balance float64 `gorm:"not null;default:0" json:"balance"`
}

// Transaction 交易记录表模型
type Transaction struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	FromAccountID uint      `gorm:"not null;index" json:"from_account_id"`
	ToAccountID   uint      `gorm:"not null;index" json:"to_account_id"`
	Amount        float64   `gorm:"not null" json:"amount"`
	CreatedAt     time.Time `gorm:"autoCreateTime" json:"created_at"`
	Status        string    `gorm:"type:varchar(20);default:'pending'" json:"status"`
	ErrorMessage  string    `gorm:"type:text" json:"error_message"`
}

var (
	ErrInsufficientBalance = errors.New("账户余额不足")
	ErrAccountNotFound     = errors.New("账户不存在")
	ErrSameAccount         = errors.New("不能向同一账户转账")
	ErrInvalidAmount       = errors.New("转账金额必须大于0")
)

func TransferMoneyWithRollback(PostgresDb *gorm.DB, fromAccountID, toAccountID uint, amount float64) error {
	// 参数验证
	if fromAccountID == toAccountID {
		return ErrSameAccount
	}

	if amount <= 0 {
		return ErrInvalidAmount
	}

	// 开始手动事务
	tx := PostgresDb.Begin()
	if tx.Error != nil {
		return fmt.Errorf("事务启动失败: %w", tx.Error)
	}

	// 确保在函数返回时处理事务
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			fmt.Printf("事务因panic回滚: %v", r)
		}
	}()

	// 1. 创建初始交易记录（状态为pending）
	transaction := Transaction{
		FromAccountID: fromAccountID,
		ToAccountID:   toAccountID,
		Amount:        amount,
		Status:        "pending",
	}
	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("Rollback,创建交易记录失败: %w", err)
	}

	// 2. 检查转出账户是否存在并锁定该行记录
	var fromAccount Account
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&fromAccount, fromAccountID).Error; err != nil {
		tx.Rollback()
		// 更新交易记录状态为失败
		PostgresDb.Model(&Transaction{}).Where("id = ?", transaction.ID).
			Updates(map[string]interface{}{
				"status":        "failed",
				"error_message": "转出账户不存在",
			})
		return fmt.Errorf("Rollback,%w: %v", ErrAccountNotFound, err)
	}

	// 3. 检查余额是否足够
	if fromAccount.Balance < amount {
		tx.Rollback()
		// 更新交易记录状态为失败
		PostgresDb.Model(&Transaction{}).Where("id = ?", transaction.ID).
			Updates(map[string]interface{}{
				"status":        "failed",
				"error_message": "账户余额不足",
			})
		return fmt.Errorf("Rollback,%w: 当前余额 %.2f, 需要金额 %.2f",
			ErrInsufficientBalance, fromAccount.Balance, amount)
	}

	// 4. 检查转入账户是否存在
	var toAccount Account
	if err := tx.First(&toAccount, toAccountID).Error; err != nil {
		tx.Rollback()
		// 更新交易记录状态为失败
		PostgresDb.Model(&Transaction{}).Where("id = ?", transaction.ID).
			Updates(map[string]interface{}{
				"status":        "failed",
				"error_message": "转入账户不存在",
			})
		return fmt.Errorf("Rollback,%w: %v", ErrAccountNotFound, err)
	}

	// 5. 从转出账户扣除金额
	if err := tx.Model(&fromAccount).
		Update("balance", gorm.Expr("balance - ?", amount)).Error; err != nil {
		tx.Rollback()
		// 更新交易记录状态为失败
		PostgresDb.Model(&Transaction{}).Where("id = ?", transaction.ID).
			Updates(map[string]interface{}{
				"status":        "failed",
				"error_message": "扣除转出账户金额失败",
			})
		return fmt.Errorf("Rollback,扣除转出账户金额失败: %w", err)
	}

	// 6. 向转入账户增加金额
	if err := tx.Model(&toAccount).
		Update("balance", gorm.Expr("balance + ?", amount)).Error; err != nil {
		tx.Rollback()
		// 更新交易记录状态为失败
		PostgresDb.Model(&Transaction{}).Where("id = ?", transaction.ID).
			Updates(map[string]interface{}{
				"status":        "failed",
				"error_message": "增加转入账户金额失败",
			})
		return fmt.Errorf("Rollback,增加转入账户金额失败: %w", err)
	}

	// 7. 更新交易记录状态为成功
	if err := tx.Model(&transaction).
		Update("status", "completed").Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("Rollback,更新交易记录状态失败: %w", err)
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("事务提交失败: %w", err)
	}

	fmt.Printf("转账成功: 从账户 %d 向账户 %d 转账 %.2f 元\n",
		fromAccountID, toAccountID, amount)
	fmt.Printf("交易记录ID: %d\n", transaction.ID)

	return nil
}
