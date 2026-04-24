package model

type Dictionaries struct {
	JournalTypes   []CodeDescription `json:"journal_types"`
	DeviceTypes    []CodeDescription `json:"device_types"`
	DiskTypes      []CodeDescription `json:"disk_types"`
	SecrecyLevels  []CodeDescription `json:"secrecy_levels"`
	DeviceStatuses []CodeDescription `json:"device_statuses"`
}

type CodeDescription struct {
	Code        string `json:"code"`
	Description string `json:"description"`
}
