package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// PINVerificationRequest represents a PIN verification request
type PINVerificationRequest struct {
	PIN string `json:"pin" binding:"required"`
}

// PINVerificationResponse represents a PIN verification response
type PINVerificationResponse struct {
	PIN           string `json:"pin"`
	IsValid       bool   `json:"isValid"`
	TaxpayerName  string `json:"taxpayerName,omitempty"`
	TaxpayerType  string `json:"taxpayerType,omitempty"`
	Status        string `json:"status,omitempty"`
	VerifiedAt    string `json:"verifiedAt"`
}

// BatchPINRequest represents a batch PIN verification request
type BatchPINRequest struct {
	PINs []string `json:"pins" binding:"required"`
}

// TCCRequest represents a TCC check request
type TCCRequest struct {
	TCCNumber string `json:"tccNumber" binding:"required"`
}

// TCCResponse represents a TCC check response
type TCCResponse struct {
	TCCNumber    string `json:"tccNumber"`
	IsValid      bool   `json:"isValid"`
	PIN          string `json:"pin,omitempty"`
	TaxpayerName string `json:"taxpayerName,omitempty"`
	IssueDate    string `json:"issueDate,omitempty"`
	ExpiryDate   string `json:"expiryDate,omitempty"`
	Status       string `json:"status,omitempty"`
	VerifiedAt   string `json:"verifiedAt"`
}

// BatchTCCRequest represents a batch TCC check request
type BatchTCCRequest struct {
	TCCs []string `json:"tccs" binding:"required"`
}

// EslipRequest represents an e-slip validation request
type EslipRequest struct {
	Eslip string `json:"eslip" binding:"required"`
}

// EslipResponse represents an e-slip validation response
type EslipResponse struct {
	Eslip       string  `json:"eslip"`
	IsValid     bool    `json:"isValid"`
	Amount      float64 `json:"amount,omitempty"`
	PayerPIN    string  `json:"payerPin,omitempty"`
	PaymentDate string  `json:"paymentDate,omitempty"`
	TaxType     string  `json:"taxType,omitempty"`
	Status      string  `json:"status,omitempty"`
	VerifiedAt  string  `json:"verifiedAt"`
}

// NILReturnRequest represents a NIL return filing request
type NILReturnRequest struct {
	PIN          string `json:"pin" binding:"required"`
	ObligationID string `json:"obligationId" binding:"required"`
	Period       string `json:"period" binding:"required"`
}

// NILReturnResponse represents a NIL return filing response
type NILReturnResponse struct {
	ReferenceNumber string `json:"referenceNumber"`
	Status          string `json:"status"`
	Message         string `json:"message"`
	PIN             string `json:"pin"`
	ObligationID    string `json:"obligationId"`
	Period          string `json:"period"`
	FiledAt         string `json:"filedAt"`
}

// TaxpayerDetails represents taxpayer details
type TaxpayerDetails struct {
	PIN          string           `json:"pin"`
	FirstName    string           `json:"firstName,omitempty"`
	LastName     string           `json:"lastName,omitempty"`
	BusinessName string           `json:"businessName,omitempty"`
	TaxpayerType string           `json:"taxpayerType"`
	Status       string           `json:"status"`
	Email        string           `json:"email,omitempty"`
	PhoneNumber  string           `json:"phoneNumber,omitempty"`
	Address      string           `json:"address,omitempty"`
	Obligations  []TaxObligation  `json:"obligations,omitempty"`
	RetrievedAt  string           `json:"retrievedAt"`
}

// TaxObligation represents a tax obligation
type TaxObligation struct {
	ObligationID   string `json:"obligationId"`
	ObligationType string `json:"obligationType"`
	Description    string `json:"description"`
	Status         string `json:"status"`
	DueDate        string `json:"dueDate,omitempty"`
}

// Verify PIN endpoint
func verifyPIN(c *gin.Context) {
	var req PINVerificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"code":  "INVALID_REQUEST",
		})
		return
	}

	// Validate PIN format (P + 9 digits + letter)
	if !isValidPINFormat(req.PIN) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid PIN format",
			"code":  "INVALID_PIN_FORMAT",
		})
		return
	}

	// Generate mock response
	response := generatePINResponse(req.PIN)
	c.JSON(http.StatusOK, response)
}

// Verify PINs batch endpoint
func verifyPINsBatch(c *gin.Context) {
	var req BatchPINRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"code":  "INVALID_REQUEST",
		})
		return
	}

	results := make([]PINVerificationResponse, 0, len(req.PINs))
	for _, pin := range req.PINs {
		if isValidPINFormat(pin) {
			results = append(results, generatePINResponse(pin))
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"results": results,
		"total":   len(results),
	})
}

// Check TCC endpoint
func checkTCC(c *gin.Context) {
	var req TCCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"code":  "INVALID_REQUEST",
		})
		return
	}

	// Validate TCC format
	if !isValidTCCFormat(req.TCCNumber) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid TCC format",
			"code":  "INVALID_TCC_FORMAT",
		})
		return
	}

	response := generateTCCResponse(req.TCCNumber)
	c.JSON(http.StatusOK, response)
}

// Check TCCs batch endpoint
func checkTCCsBatch(c *gin.Context) {
	var req BatchTCCRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"code":  "INVALID_REQUEST",
		})
		return
	}

	results := make([]TCCResponse, 0, len(req.TCCs))
	for _, tcc := range req.TCCs {
		if isValidTCCFormat(tcc) {
			results = append(results, generateTCCResponse(tcc))
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"results": results,
		"total":   len(results),
	})
}

// Validate e-slip endpoint
func validateEslip(c *gin.Context) {
	var req EslipRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"code":  "INVALID_REQUEST",
		})
		return
	}

	response := generateEslipResponse(req.Eslip)
	c.JSON(http.StatusOK, response)
}

// File NIL return endpoint
func fileNILReturn(c *gin.Context) {
	var req NILReturnRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body",
			"code":  "INVALID_REQUEST",
		})
		return
	}

	// Validate PIN format
	if !isValidPINFormat(req.PIN) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid PIN format",
			"code":  "INVALID_PIN_FORMAT",
		})
		return
	}

	response := generateNILReturnResponse(req)
	c.JSON(http.StatusOK, response)
}

// Get taxpayer details endpoint
func getTaxpayerDetails(c *gin.Context) {
	pin := c.Param("pin")

	if !isValidPINFormat(pin) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid PIN format",
			"code":  "INVALID_PIN_FORMAT",
		})
		return
	}

	response := generateTaxpayerDetails(pin, true)
	c.JSON(http.StatusOK, response)
}

// Get tax obligations endpoint
func getTaxObligations(c *gin.Context) {
	pin := c.Param("pin")

	if !isValidPINFormat(pin) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid PIN format",
			"code":  "INVALID_PIN_FORMAT",
		})
		return
	}

	obligations := generateTaxObligations()
	c.JSON(http.StatusOK, gin.H{
		"pin":         pin,
		"obligations": obligations,
		"total":       len(obligations),
	})
}

// Helper functions

func isValidPINFormat(pin string) bool {
	if len(pin) != 11 {
		return false
	}
	if pin[0] != 'P' && pin[0] != 'p' {
		return false
	}
	// Check if middle 9 characters are digits
	for i := 1; i < 10; i++ {
		if pin[i] < '0' || pin[i] > '9' {
			return false
		}
	}
	// Check if last character is a letter
	lastChar := pin[10]
	if !((lastChar >= 'A' && lastChar <= 'Z') || (lastChar >= 'a' && lastChar <= 'z')) {
		return false
	}
	return true
}

func isValidTCCFormat(tcc string) bool {
	return strings.HasPrefix(strings.ToUpper(tcc), "TCC") && len(tcc) >= 6
}

func generatePINResponse(pin string) PINVerificationResponse {
	pin = strings.ToUpper(pin)

	// 90% valid, 10% invalid for variety
	isValid := rand.Float64() < 0.9

	response := PINVerificationResponse{
		PIN:        pin,
		IsValid:    isValid,
		VerifiedAt: time.Now().Format(time.RFC3339),
	}

	if isValid {
		response.TaxpayerName = generateTaxpayerName(pin)
		response.TaxpayerType = randomChoice([]string{"Individual", "Company", "Partnership"})
		response.Status = "Active"
	} else {
		response.Status = "Invalid"
	}

	return response
}

func generateTCCResponse(tccNumber string) TCCResponse {
	tccNumber = strings.ToUpper(tccNumber)

	// 85% valid, 15% invalid
	isValid := rand.Float64() < 0.85

	response := TCCResponse{
		TCCNumber:  tccNumber,
		IsValid:    isValid,
		VerifiedAt: time.Now().Format(time.RFC3339),
	}

	if isValid {
		response.PIN = generateRandomPIN()
		response.TaxpayerName = generateTaxpayerName(response.PIN)
		response.IssueDate = time.Now().AddDate(0, -6, 0).Format("2006-01-02")
		response.ExpiryDate = time.Now().AddDate(0, 6, 0).Format("2006-01-02")
		response.Status = "Valid"
	} else {
		response.Status = "Expired"
	}

	return response
}

func generateEslipResponse(eslip string) EslipResponse {
	isValid := rand.Float64() < 0.85

	response := EslipResponse{
		Eslip:      eslip,
		IsValid:    isValid,
		VerifiedAt: time.Now().Format(time.RFC3339),
	}

	if isValid {
		response.Amount = float64(rand.Intn(1000000)) + rand.Float64()
		response.PayerPIN = generateRandomPIN()
		response.PaymentDate = time.Now().AddDate(0, 0, -rand.Intn(30)).Format("2006-01-02")
		response.TaxType = randomChoice([]string{"VAT", "PAYE", "Corporate Tax", "Withholding Tax"})
		response.Status = "Verified"
	} else {
		response.Status = "Invalid"
	}

	return response
}

func generateNILReturnResponse(req NILReturnRequest) NILReturnResponse {
	status := randomChoice([]string{"Accepted", "Pending", "Rejected"})

	response := NILReturnResponse{
		ReferenceNumber: fmt.Sprintf("NIL-%d", time.Now().Unix()),
		Status:          status,
		PIN:             req.PIN,
		ObligationID:    req.ObligationID,
		Period:          req.Period,
		FiledAt:         time.Now().Format(time.RFC3339),
	}

	switch status {
	case "Accepted":
		response.Message = "NIL return has been successfully filed and accepted"
	case "Pending":
		response.Message = "NIL return is pending review"
	case "Rejected":
		response.Message = "NIL return was rejected. Please check obligation details"
	}

	return response
}

func generateTaxpayerDetails(pin string, includeObligations bool) TaxpayerDetails {
	pin = strings.ToUpper(pin)
	taxpayerType := randomChoice([]string{"Individual", "Company", "Partnership"})

	details := TaxpayerDetails{
		PIN:          pin,
		TaxpayerType: taxpayerType,
		Status:       "Active",
		RetrievedAt:  time.Now().Format(time.RFC3339),
	}

	if taxpayerType == "Individual" {
		details.FirstName = randomChoice([]string{"John", "Jane", "David", "Mary", "Peter", "Sarah"})
		details.LastName = randomChoice([]string{"Mwangi", "Kamau", "Ochieng", "Wanjiku", "Otieno", "Njeri"})
	} else {
		details.BusinessName = randomChoice([]string{
			"Acme Corporation Ltd",
			"Kenya Traders Ltd",
			"East Africa Solutions",
			"Nairobi Enterprises",
			"Savannah Industries",
		})
	}

	details.Email = fmt.Sprintf("taxpayer%s@example.com", pin[1:6])
	details.PhoneNumber = fmt.Sprintf("+254%d", 700000000+rand.Intn(99999999))
	details.Address = "Nairobi, Kenya"

	if includeObligations {
		details.Obligations = generateTaxObligations()
	}

	return details
}

func generateTaxObligations() []TaxObligation {
	obligations := []TaxObligation{
		{
			ObligationID:   "OBL001",
			ObligationType: "VAT",
			Description:    "Value Added Tax",
			Status:         "Active",
			DueDate:        time.Now().AddDate(0, 1, 20).Format("2006-01-02"),
		},
		{
			ObligationID:   "OBL002",
			ObligationType: "PAYE",
			Description:    "Pay As You Earn",
			Status:         "Active",
			DueDate:        time.Now().AddDate(0, 1, 9).Format("2006-01-02"),
		},
	}

	// Randomly include additional obligations
	if rand.Float64() < 0.5 {
		obligations = append(obligations, TaxObligation{
			ObligationID:   "OBL003",
			ObligationType: "WHT",
			Description:    "Withholding Tax",
			Status:         "Active",
			DueDate:        time.Now().AddDate(0, 1, 20).Format("2006-01-02"),
		})
	}

	return obligations
}

func generateTaxpayerName(pin string) string {
	// Use PIN to generate consistent but random-looking name
	rand.Seed(int64(hashString(pin)))
	defer rand.Seed(time.Now().UnixNano()) // Reset seed

	firstNames := []string{"John", "Jane", "David", "Mary", "Peter", "Sarah", "James", "Alice"}
	lastNames := []string{"Mwangi", "Kamau", "Ochieng", "Wanjiku", "Otieno", "Njeri", "Kipchoge", "Mutua"}
	companies := []string{
		"Acme Corporation Ltd",
		"Kenya Traders Ltd",
		"East Africa Solutions",
		"Nairobi Enterprises",
		"Savannah Industries Ltd",
		"Highland Coffee Co",
		"Coastal Logistics Ltd",
	}

	if rand.Float64() < 0.6 {
		return companies[rand.Intn(len(companies))]
	}
	return fmt.Sprintf("%s %s", firstNames[rand.Intn(len(firstNames))], lastNames[rand.Intn(len(lastNames))])
}

func generateRandomPIN() string {
	digits := rand.Intn(900000000) + 100000000
	letter := string(rune('A' + rand.Intn(26)))
	return fmt.Sprintf("P%09d%s", digits, letter)
}

func randomChoice(choices []string) string {
	return choices[rand.Intn(len(choices))]
}

func hashString(s string) int {
	hash := 0
	for _, char := range s {
		hash = (hash*31 + int(char)) % 1000000007
	}
	return hash
}
