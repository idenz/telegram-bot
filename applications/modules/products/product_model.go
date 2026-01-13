package products

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"time"
)

type Models struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name         string             `bson:"name" json:"name"`
	Description  string             `bson:"description" json:"description"`
	SKU          string             `bson:"sku" json:"sku"`
	HargaBeli    int64              `bson:"harga_beli" json:"harga_beli"`
	Price        int64              `bson:"price" json:"price"`
	PricePerType int64              `bson:"price_per_type" json:"price_per_type"`
	Stock        int                `bson:"stock" json:"stock"` // stok utama (dalam pcs)
	Category     string             `bson:"category" json:"category"`
	Type         string             `bson:"type" json:"type"`                 // pcs / box / ikat
	QtyPerType   int                `bson:"qty_per_type" json:"qty_per_type"` // isi per type (contoh: 1 ikat = 10 pcs)
	Brand        string             `bson:"brand,omitempty" json:"brand,omitempty"`
	Images       []string           `bson:"images,omitempty" json:"images,omitempty"`
	Score        float64            `bson:"score,omitempty" json:"score,omitempty"`

	CreatedAt time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time `bson:"updated_at" json:"updated_at"`
}

type Repository struct {
	collection *mongo.Collection
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		collection: db.Collection("products"),
	}
}
