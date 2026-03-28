package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	Id     primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	Name   string             `bson:"name,omitempty" json:"name,omitempty"`
	Gender string             `bson:"gender,omitempty" json:"gender,omitempty"`
	Age    int                `bson:"age,omitempty" json:"age,omitempty"`
}
