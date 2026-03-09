package persistence

import (
	"context"
	"errors"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type mongoBase struct {
	collection *mongo.Collection
}

func newMongoBase(db *mongo.Database, collection string) mongoBase {
	return mongoBase{collection: db.Collection(collection)}
}

func (b mongoBase) create(entity interface{}) error {
	doc, err := bson.Marshal(entity)
	if err != nil {
		return err
	}

	var data bson.M
	if err := bson.Unmarshal(doc, &data); err != nil {
		return err
	}

	id, _ := data["id"].(string)
	if id == "" {
		id = primitive.NewObjectID().Hex()
		data["id"] = id
	}

	_, err = b.collection.InsertOne(context.Background(), data)
	return err
}

func (b mongoBase) findByID(id string, out interface{}) error {
	err := b.collection.FindOne(context.Background(), bson.M{"id": id}).Decode(out)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil
	}
	return err
}

func (b mongoBase) findAll(out interface{}) error {
	cursor, err := b.collection.Find(context.Background(), bson.M{})
	if err != nil {
		return err
	}
	defer cursor.Close(context.Background())

	return cursor.All(context.Background(), out)
}

func (b mongoBase) update(id string, entity interface{}) error {
	doc, err := bson.Marshal(entity)
	if err != nil {
		return err
	}

	var data bson.M
	if err := bson.Unmarshal(doc, &data); err != nil {
		return err
	}
	data["id"] = id

	_, err = b.collection.UpdateOne(context.Background(), bson.M{"id": id}, bson.M{"$set": data})
	return err
}

func (b mongoBase) delete(id string) error {
	_, err := b.collection.DeleteOne(context.Background(), bson.M{"id": id})
	return err
}

func objectIDToHex(id interface{}) string {
	if oid, ok := id.(primitive.ObjectID); ok {
		return oid.Hex()
	}
	return ""
}
