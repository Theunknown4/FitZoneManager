package abbonamento

type AbbonamentoFilter struct {
	ValidOnly   string `form:"validOnly"`
	ExpiredOnly string `form:"expiredOnly"`
}
