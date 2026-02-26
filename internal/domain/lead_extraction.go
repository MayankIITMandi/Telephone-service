package domain

type LeadExtraction struct {
	Name         string `json:"name"`
	Company      string `json:"company"`
	Requirement  string `json:"requirement"`
	Budget       string `json:"budget"`
	Timeline     string `json:"timeline"`
	IsComplete   bool   `json:"is_complete"`
	NextQuestion string `json:"next_question"`
}
