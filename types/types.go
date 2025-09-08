package types

type User struct {
	ID   int `gorm:"autoIncrement"`
	Name string
}

type OtelAttribues struct {
	Key   string
	Value any
}

type OtelAttribuesPrimitive struct {
	Key   string
	Value string
}
