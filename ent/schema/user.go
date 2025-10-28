package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.Text("username").Unique().NotEmpty(),
		field.Text("password").NotEmpty(),
		field.Text("email").NotEmpty().Unique(),
		field.Text("first_name"),
		field.Text("last_name"),
		field.Bool("is_admin").Default(false),
		field.Bool("is_active").Default(true),
		field.Time("created_at").Default(time.Now()),
		field.Time("updated_at").Default(time.Now()),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return nil
}
