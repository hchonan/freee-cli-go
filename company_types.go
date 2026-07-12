package main

type company struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	NameKana    string `json:"name_kana"`
	DisplayName string `json:"display_name"`
	Role        string `json:"role"`
}
