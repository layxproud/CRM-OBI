package model

type Journal struct {
	ID                     int    `json:"id"`
	Name                   string `json:"name"`
	JournalNumber          string `json:"journal_number"`
	JournalType            string `json:"journal_type"`
	JournalTypeDescription string `json:"journal_type_description"`
	TotalEntries           int    `json:"total_entries"`
	ActiveEntries          int    `json:"active_entries"`
	ReadyEntries           int    `json:"ready_entries"`
	LastEntryNumber        int    `json:"last_entry_number"`
}

type PostJournalRequest struct {
	Name          string `json:"name"`
	JournalNumber string `json:"journal_number"`
	JournalType   string `json:"journal_type"`
}

type PostJournalResponse struct {
	ID string `json:"id"`
}
