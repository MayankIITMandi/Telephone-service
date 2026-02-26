package domain

type ConversationState string

const (
	StateStart          ConversationState = "START"
	StateAskName        ConversationState = "ASK_NAME"
	StateAskCompany     ConversationState = "ASK_COMPANY"
	StateAskRequirement ConversationState = "ASK_REQUIREMENT"
	StateAskBudget      ConversationState = "ASK_BUDGET"
	StateAskTimeline    ConversationState = "ASK_TIMELINE"
	StateConfirm        ConversationState = "CONFIRM"
	StateComplete       ConversationState = "COMPLETE"
)

type Conversation struct {
	SessionID   string
	State       ConversationState
	Name        string
	Company     string
	Requirement string
	Budget      string
	Timeline    string
	Transcript  string
}
