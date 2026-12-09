package abbonamento

import "time"

type AbbonamentoFilter struct {
	ValidOnly     string     `form:"validOnly"`
	ExpiredOnly   string     `form:"expiredOnly"`
	ExpiringIn    string     `form:"expiringIn"`
	ExpiresBefore *time.Time `form:"-"`
}
