package message

import "gorm.io/gorm"

/**
https://gorm.io/docs/models.html
Models are defined using normal structs
*/

type Msg struct {
	// Embedding in Your Struct: You can embed gorm.Model directly in your structs to include these fields automatically. This is useful for maintaining consistency across different models and leveraging GORM’s built-in conventions
	gorm.Model
	Title string
	Body  string
	To    string
	From  string
}
