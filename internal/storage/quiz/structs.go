package quiz

import "go.mongodb.org/mongo-driver/v2/bson"

type Question struct {
	ID       bson.ObjectID `bson:"_id,omitempty"`
	UserID   int           `bson:"user_id"`
	UserName string        `bson:"user_name"`
	Text     string        `bson:"text"`
	Answer   string        `bson:"answer"`
}
