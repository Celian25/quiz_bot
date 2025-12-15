package entity

type Question struct {
	From   string
	Text   string
	Answer string
}

type AddQuestion struct {
	UserID int64
	Question
}
