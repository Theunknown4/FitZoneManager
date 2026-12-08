package cliente

type ClienteFilter struct {
	Nome    string `form:"nome"`
	Cognome string `form:"cognome"`
}
