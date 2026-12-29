package models

type History struct {
	Days []Day
}

type Day struct {
	Date    string
	Entries []Entry
}

type Entry struct {
	Time   string
	Action string
	Item   string
}
