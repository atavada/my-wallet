package controllers

import (
	"context"
	"net/http"
	"strconv"

	"github.com/atavada/my-wallet/config"
	"github.com/atavada/my-wallet/models"

	"github.com/gin-gonic/gin"
)

// GetTransactionsByUserId gets all transactions for a specific user
func GetTransactionsByUserId(c *gin.Context) {
	userId := c.Param("userId")

	rows, err := config.DB.Query(
		context.Background(),
		"SELECT id, user_id, title, amount, category, created_at FROM transactions WHERE user_id = $1 ORDER BY created_at DESC",
		userId,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}
	defer rows.Close()

	var transactions []models.Transaction

	for rows.Next() {
		var transaction models.Transaction
		if err := rows.Scan(
			&transaction.ID,
			&transaction.UserID,
			&transaction.Title,
			&transaction.Amount,
			&transaction.Category,
			&transaction.CreatedAt,
		); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
			return
		}
		transactions = append(transactions, transaction)
	}

	// Return empty array instead of null if no transactions
	if transactions == nil {
		transactions = []models.Transaction{}
	}

	c.JSON(http.StatusOK, transactions)
}

// CreateTransaction creates a new transaction
func CreateTransaction(c *gin.Context) {
	var req models.CreateTransactionRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "All fields are required"})
		return
	}

	var transaction models.Transaction

	err := config.DB.QueryRow(
		context.Background(),
		`INSERT INTO transactions(user_id, title, amount, category)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, user_id, title, amount, category, created_at`,
		req.UserID,
		req.Title,
		req.Amount,
		req.Category,
	).Scan(
		&transaction.ID,
		&transaction.UserID,
		&transaction.Title,
		&transaction.Amount,
		&transaction.Category,
		&transaction.CreatedAt,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}

	c.JSON(http.StatusCreated, transaction)
}

// DeleteTransaction deletes a transaction by ID
func DeleteTransaction(c *gin.Context) {
	idParam := c.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid transaction ID"})
		return
	}

	result, err := config.DB.Exec(
		context.Background(),
		"DELETE FROM transactions WHERE id = $1",
		id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}

	rowsAffected := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"message": "Transaction not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Transaction deleted successfully"})
}

// GetSummaryByUserId gets financial summary for a user
func GetSummaryByUserId(c *gin.Context) {
	userId := c.Param("userId")

	var summary models.Summary

	// Get balance
	err := config.DB.QueryRow(
		context.Background(),
		"SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE user_id = $1",
		userId,
	).Scan(&summary.Balance)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}

	// Get income
	err = config.DB.QueryRow(
		context.Background(),
		"SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE user_id = $1 AND amount > 0",
		userId,
	).Scan(&summary.Income)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}

	// Get expenses
	err = config.DB.QueryRow(
		context.Background(),
		"SELECT COALESCE(SUM(amount), 0) FROM transactions WHERE user_id = $1 AND amount < 0",
		userId,
	).Scan(&summary.Expenses)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Internal server error"})
		return
	}

	c.JSON(http.StatusOK, summary)
}