package models

import "time"

type PharmacyItem struct {
	ID             int64     `json:"id"`
	TenantID       int64     `json:"tenant_id"`
	SKU            string    `json:"sku"`
	Name           string    `json:"name"`
	LotNumber      *string   `json:"lot_number"`
	ExpiresOn      *string   `json:"expires_on"`
	UnitPriceCents int64     `json:"unit_price_cents" db:",default"`
	IsActive       bool      `json:"is_active" db:",default"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type PharmacyLedger struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenant_id"`
	ItemID        int64     `json:"item_id"`
	UserID        int64     `json:"user_id"`
	MovementType  string    `json:"movement_type"`
	QuantityDelta int64     `json:"quantity_delta"`
	BalanceAfter  int64     `json:"balance_after"`
	Reference     *string   `json:"reference"`
	EntryHash     string    `json:"entry_hash"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type POSSale struct {
	ID            int64     `json:"id"`
	TenantID      int64     `json:"tenant_id"`
	CashierUserID int64     `json:"cashier_user_id"`
	PatientName   string    `json:"patient_name"`
	PaymentMethod string    `json:"payment_method"`
	SubtotalCents int64     `json:"subtotal_cents" db:",default"`
	TaxCents      int64     `json:"tax_cents" db:",default"`
	TotalCents    int64     `json:"total_cents" db:",default"`
	Status        string    `json:"status" db:",default"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (POSSale) Table() string { return "pos_sales" }

type Employee struct {
	ID               int64     `json:"id"`
	TenantID         int64     `json:"tenant_id"`
	FullName         string    `json:"full_name"`
	RoleTitle        string    `json:"role_title"`
	RFCEncrypted     *string   `json:"-"`
	NSSEncrypted     *string   `json:"-"`
	DailySalaryCents int64     `json:"daily_salary_cents" db:",default"`
	IsActive         bool      `json:"is_active" db:",default"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
