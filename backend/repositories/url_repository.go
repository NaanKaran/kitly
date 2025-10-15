package repositories

import (
	"backend/models"
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type URLRepository interface {
	Create(ctx context.Context, url *models.URL) error
	FindByOriginalURL(ctx context.Context, originalURL string) (*models.URL, error)
	FindByShortCode(ctx context.Context, shortCode string) (*models.URL, error)
	FindByCustomAlias(ctx context.Context, customAlias string) (*models.URL, error)
	FindAll(ctx context.Context) ([]models.URL, error)
	IncrementClicks(ctx context.Context, shortCode string) error
	Delete(ctx context.Context, shortCode string) (int64, error)
}

type urlRepository struct {
	collection *mongo.Collection
}

func NewURLRepository(db *mongo.Database) URLRepository {
	return &urlRepository{
		collection: db.Collection("urls"),
	}
}

func (r *urlRepository) Create(ctx context.Context, url *models.URL) error {
	url.ID = primitive.NewObjectID()
	url.CreatedAt = time.Now()
	url.UpdatedAt = time.Now()

	_, err := r.collection.InsertOne(ctx, url)
	return err
}

func (r *urlRepository) FindByOriginalURL(ctx context.Context, originalURL string) (*models.URL, error) {
	var url models.URL
	err := r.collection.FindOne(ctx, bson.M{"original_url": originalURL}).Decode(&url)
	if err != nil {
		return nil, err
	}
	return &url, nil
}

func (r *urlRepository) FindByShortCode(ctx context.Context, shortCode string) (*models.URL, error) {
	var url models.URL
	err := r.collection.FindOne(ctx, bson.M{"short_code": shortCode}).Decode(&url)
	if err != nil {
		return nil, err
	}
	return &url, nil
}

func (r *urlRepository) FindByCustomAlias(ctx context.Context, customAlias string) (*models.URL, error) {
	var url models.URL
	err := r.collection.FindOne(ctx, bson.M{"custom_alias": customAlias}).Decode(&url)
	if err != nil {
		return nil, err
	}
	return &url, nil
}

func (r *urlRepository) FindAll(ctx context.Context) ([]models.URL, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var urls []models.URL
	if err = cursor.All(ctx, &urls); err != nil {
		return nil, err
	}

	return urls, nil
}

func (r *urlRepository) IncrementClicks(ctx context.Context, shortCode string) error {
	_, err := r.collection.UpdateOne(
		ctx,
		bson.M{"short_code": shortCode},
		bson.M{
			"$inc": bson.M{"clicks": 1},
			"$set": bson.M{"updated_at": time.Now()},
		},
	)
	return err
}

func (r *urlRepository) Delete(ctx context.Context, shortCode string) (int64, error) {
	result, err := r.collection.DeleteOne(ctx, bson.M{"short_code": shortCode})
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}
