package main

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

// Transaction model (Phase 1 - minimal, expandable later)
type Transaction struct {
	ID              string  `json:"id"`
	Amount          float64 `json:"amount"`
	Merchant        string  `json:"merchant"`
	Status          string  `json:"status"`
	ConfidenceScore int     `json:"confidence_score"`
	CreatedAt       string  `json:"created_at"`
}

var transactions []Transaction
var merchantAliases = map[string]string{}

func getMerchantKey(input string) string {
	name := strings.ToLower(input)
	reDigits := regexp.MustCompile(`\d+`)
	name = reDigits.ReplaceAllString(name, "")
	name = strings.Join(strings.Fields(name), " ")
	return name
}

func resolveMerchant(input string) string {
	key := getMerchantKey(input)

	if val, ok := merchantAliases[key]; ok {
		return val
	}

	normalized := normalizeMerchant(input)
	merchantAliases[key] = normalized

	fmt.Println("RAW:", input)
	fmt.Println("KEY:", key)
	fmt.Println("RESOLVED:", merchantAliases[key])
	fmt.Println("----")

	return normalized
}

func normalizeMerchant(input string) string {
	name := strings.ToLower(input)

	// remove digits (e.g., phone numbers, codes)
	reDigits := regexp.MustCompile(`\d+`)
	name = reDigits.ReplaceAllString(name, "")

	// remove common noisy tokens
	replacements := []string{
		"ltd", "llp", "pvt", "private",
		"upi", "pay", "store", "traders",
		"india", "services", "service",
	}
	for _, r := range replacements {
		name = strings.ReplaceAll(name, r, "")
	}

	// collapse extra spaces
	name = strings.Join(strings.Fields(name), " ")

	// title case (simple for now)
	return strings.Title(strings.TrimSpace(name))
}

func main() {
	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Get all transactions
	router.GET("/transactions", func(c *gin.Context) {
		c.JSON(http.StatusOK, transactions)
	})

	// Create transaction
	router.POST("/transactions", func(c *gin.Context) {
		var tx Transaction

		if err := c.ShouldBindJSON(&tx); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		tx.Merchant = resolveMerchant(tx.Merchant)

		// Default confidence for initiated (if field exists in later struct)
		if tx.ConfidenceScore == 0 {
			tx.ConfidenceScore = 40
		}

		transactions = append(transactions, tx)
		c.JSON(http.StatusOK, tx)
	})

	router.POST("/merchant/alias", func(c *gin.Context) {
		var body struct {
			Raw     string `json:"raw"`
			Correct string `json:"correct"`
		}

		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		key := getMerchantKey(body.Raw)
		merchantAliases[key] = body.Correct

		c.JSON(http.StatusOK, gin.H{"status": "updated"})
	})

	router.PUT("/transactions/:id", func(c *gin.Context) {
		id := c.Param("id")

		var updated Transaction
		if err := c.ShouldBindJSON(&updated); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		for i, tx := range transactions {
			if tx.ID == id {
				transactions[i].Status = updated.Status

				// Confidence logic
				switch updated.Status {
				case "processing":
					transactions[i].ConfidenceScore = 50
				case "pending":
					transactions[i].ConfidenceScore = 60
				case "success":
					transactions[i].ConfidenceScore = 100
				case "failed":
					transactions[i].ConfidenceScore = 0
				}

				c.JSON(http.StatusOK, transactions[i])
				return
			}
		}

		c.JSON(http.StatusNotFound, gin.H{"error": "Transaction not found"})
	})

	router.Run(":8080")
}
