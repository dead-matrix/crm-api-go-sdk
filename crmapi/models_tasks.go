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
	// Incomplete: the task is still running or paused, the log will grow.
	Incomplete bool `json:"incomplete,omitempty"`
	// Truncated: only the last lines of an incomplete log are in Content.
	Truncated bool `json:"truncated,omitempty"`
}

type ActiveTasksResult struct {
	Text string `json:"text"`
}
