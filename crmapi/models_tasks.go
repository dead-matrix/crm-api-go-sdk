package crmapi

type TaskListItem struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
	Hide bool   `json:"hide"`
}

type TaskInfoResult struct {
	Text            string   `json:"text"`
	AccountIDs      []int64  `json:"account_ids,omitempty"`
	AccountSessions []string `json:"account_sessions,omitempty"`
}

type TaskLogResult struct {
	Filename *string `json:"filename,omitempty"`
	Content  []byte  `json:"content"`
}

type ActiveTasksResult struct {
	Text string `json:"text"`
}
