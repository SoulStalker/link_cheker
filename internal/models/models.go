package models

import "time"

// LinkStatus - статус проверки ссылки
type LinkStatus struct {
	Link   string `json:"link"`
	Status string `json:"status"`
}

// CheckRequest - запрос на проверку ссылок
type CheckRequest struct {
	Links []string `json:"links"`
}

// CheckResponse - ответ с результатами проверки
type CheckResponse struct {
	Links    map[string]string `json:"links"`
	LinksNum int               `json:"links_num"`
}

// ReportRequest - запрос на генерацию отчета
type ReportRequest struct {
	LinksList []int `json:"links_list"`
}

// LinkCheck результат проверки одной ссылки
type LinkCheck struct {
	Link      string
	Status    string
	Timestamp time.Time
}

// CheckBatch набор проверок с уникальным номером
type CheckBatch struct {
	ID        int
	Checks    []LinkCheck
	Timestamp time.Time
}
