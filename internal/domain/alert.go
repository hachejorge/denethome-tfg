package domain

type Alert struct {
	Type    string
	Message string
}

type AlertPreference struct {
	AlertType string
	Enabled   bool
}
