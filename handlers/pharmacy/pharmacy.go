package pharmacy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"slices"

	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/security"
	"app/tenancy"
)

var allowedMovements = []string{"entrada", "dispensacion", "ajuste_positivo", "ajuste_negativo", "merma"}
var allowedPayments = []string{"efectivo", "tarjeta", "transferencia"}

type StoreItemInput struct {
	SKU            string  `json:"sku"`
	Name           string  `json:"name"`
	LotNumber      *string `json:"lot_number"`
	ExpiresOn      *string `json:"expires_on"`
	UnitPriceCents int64   `json:"unit_price_cents"`
}

func (f *StoreItemInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SKU, rule.Required, rule.Max(40)),
		rule.Field(&f.Name, rule.Required, rule.Max(160)),
		rule.Field(&f.UnitPriceCents, rule.Min(0)),
	)
}

type StoreMovementInput struct {
	ItemID       int64   `json:"item_id"`
	MovementType string  `json:"movement_type"`
	Quantity     int64   `json:"quantity"`
	Reference    *string `json:"reference"`
}

func (f *StoreMovementInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ItemID, rule.Required, rule.Min(1)),
		rule.Field(&f.MovementType, rule.Required),
		rule.Field(&f.Quantity, rule.Required, rule.Min(1)),
	)
}

type StoreSaleInput struct {
	PatientName   string `json:"patient_name"`
	PaymentMethod string `json:"payment_method"`
	SubtotalCents int64  `json:"subtotal_cents"`
	TaxCents      int64  `json:"tax_cents"`
}

func (f *StoreSaleInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PatientName, rule.Required, rule.Max(160)),
		rule.Field(&f.PaymentMethod, rule.Required),
		rule.Field(&f.SubtotalCents, rule.Required, rule.Min(1)),
		rule.Field(&f.TaxCents, rule.Min(0)),
	)
}

type StoreEmployeeInput struct {
	FullName         string  `json:"full_name"`
	RoleTitle        string  `json:"role_title"`
	RFC              *string `json:"rfc"`
	NSS              *string `json:"nss"`
	DailySalaryCents int64   `json:"daily_salary_cents"`
}

func (f *StoreEmployeeInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FullName, rule.Required, rule.Max(160)),
		rule.Field(&f.RoleTitle, rule.Required, rule.Max(80)),
		rule.Field(&f.DailySalaryCents, rule.Min(0)),
	)
}

func Index(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)

	items, err := model.Query[models.PharmacyItem]().WhereEq("tenant_id", tenant.ID).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	ledger, err := model.Query[models.PharmacyLedger]().WhereEq("tenant_id", tenant.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	sales, err := model.Query[models.POSSale]().WhereEq("tenant_id", tenant.ID).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	employees, err := model.Query[models.Employee]().WhereEq("tenant_id", tenant.ID).OrderBy("full_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Pharmacy/Index", inertia.Props{
		"items":     items,
		"ledger":    ledger,
		"sales":     sales,
		"employees": employees,
	})
}

func StoreItem(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[StoreItemInput]()
	if err != nil {
		return web.Fail(err)
	}

	item := models.PharmacyItem{
		TenantID:       tenant.ID,
		SKU:            form.SKU,
		Name:           form.Name,
		LotNumber:      form.LotNumber,
		ExpiresOn:      form.ExpiresOn,
		UnitPriceCents: form.UnitPriceCents,
		IsActive:       true,
	}
	if err := model.Create(r, &item); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "pharmacy.item_created", "pharmacy_items", item.ID, map[string]any{"sku": item.SKU})

	return web.RedirectRoute("pharmacy.index").With("status", "Medicamento/insumo registrado.")
}

func StoreMovement(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)

	form, err := r.Validate[StoreMovementInput]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(allowedMovements, form.MovementType) {
		return web.Invalid("movement_type", "Tipo de movimiento inválido.")
	}

	if _, err := model.Query[models.PharmacyItem]().WhereEq("tenant_id", tenant.ID).WhereEq("id", form.ItemID).First(r); err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	delta := form.Quantity
	if form.MovementType == "dispensacion" || form.MovementType == "ajuste_negativo" || form.MovementType == "merma" {
		delta = -form.Quantity
	}

	var currentBalance int64
	var prevHash string
	entries, err := model.Query[models.PharmacyLedger]().
		WhereEq("tenant_id", tenant.ID).
		WhereEq("item_id", form.ItemID).
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(entries) > 0 {
		last := entries[len(entries)-1]
		currentBalance = last.BalanceAfter
		prevHash = last.EntryHash
	}

	nextBalance := currentBalance + delta
	if nextBalance < 0 {
		return web.Invalid("quantity", "Existencia insuficiente en el libro de farmacia.")
	}

	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d|%s|%d|%d", prevHash, tenant.ID, form.ItemID, form.MovementType, delta, nextBalance)))
	entry := models.PharmacyLedger{
		TenantID:      tenant.ID,
		ItemID:        form.ItemID,
		UserID:        user.ID,
		MovementType:  form.MovementType,
		QuantityDelta: delta,
		BalanceAfter:  nextBalance,
		Reference:     form.Reference,
		EntryHash:     hex.EncodeToString(sum[:]),
	}
	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "pharmacy.ledger_appended", "pharmacy_ledger", entry.ID, map[string]any{
		"item_id":       entry.ItemID,
		"delta":         entry.QuantityDelta,
		"balance_after": entry.BalanceAfter,
	})

	return web.RedirectRoute("pharmacy.index").With("status", "Movimiento registrado en el libro inmutable de farmacia.")
}

func StoreSale(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	user := models.CurrentUser(r)

	form, err := r.Validate[StoreSaleInput]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(allowedPayments, form.PaymentMethod) {
		return web.Invalid("payment_method", "Método de pago no válido.")
	}

	sale := models.POSSale{
		TenantID:      tenant.ID,
		CashierUserID: user.ID,
		PatientName:   form.PatientName,
		PaymentMethod: form.PaymentMethod,
		SubtotalCents: form.SubtotalCents,
		TaxCents:      form.TaxCents,
		TotalCents:    form.SubtotalCents + form.TaxCents,
		Status:        "paid",
	}
	if err := model.Create(r, &sale); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "pos.sale_created", "pos_sales", sale.ID, map[string]any{"total_cents": sale.TotalCents})

	return web.RedirectRoute("pharmacy.index").With("status", "Venta POS registrada.")
}

func StoreEmployee(r *web.Request) *web.Response {
	tenant, _ := tenancy.FromContext(r)
	form, err := r.Validate[StoreEmployeeInput]()
	if err != nil {
		return web.Fail(err)
	}

	var rfcEnc, nssEnc *string
	if form.RFC != nil && *form.RFC != "" {
		enc, err := crypt.EncryptString(r, *form.RFC)
		if err != nil {
			return web.Fail(err)
		}
		rfcEnc = &enc
	}
	if form.NSS != nil && *form.NSS != "" {
		enc, err := crypt.EncryptString(r, *form.NSS)
		if err != nil {
			return web.Fail(err)
		}
		nssEnc = &enc
	}

	emp := models.Employee{
		TenantID:         tenant.ID,
		FullName:         form.FullName,
		RoleTitle:        form.RoleTitle,
		RFCEncrypted:     rfcEnc,
		NSSEncrypted:     nssEnc,
		DailySalaryCents: form.DailySalaryCents,
		IsActive:         true,
	}
	if err := model.Create(r, &emp); err != nil {
		return web.Fail(err)
	}

	_ = security.RecordAudit(r, "rrhh.employee_created", "employees", emp.ID, map[string]any{"full_name": emp.FullName})

	return web.RedirectRoute("pharmacy.index").With("status", "Personal registrado con datos fiscales cifrados.")
}
