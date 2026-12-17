package crmapi

type TaskListItem struct {
	ID   int64  `json:"id"`
	Text string `json:"text"`
	Hide bool   `json:"hide"`
	// State: состояние задачи от CRM (running, succeeded, paused, stopped, failed, unknown).
	// Пусто, если CRM старой версии и поле не прислала.
	State string `json:"state,omitempty"`
}

type TaskInfoResult struct {
	Text string `json:"text"`
}

type TaskLogResult struct {
	Filename *string `json:"filename,omitempty"`
	Content  []byte  `json:"content"`
}

type ActiveTasksResult struct {
	Text string `json:"text"`
}
