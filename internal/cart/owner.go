package cart

// Owner — чья корзина: пользователя или гостя (анонимный cart_id из куки).
// Ровно одно из полей должно быть заполнено.

type Owner struct {
	UserID *int
	AnonID *string
}

func (o Owner) condition() (string, any) {
	if o.UserID != nil {
		return "c.user_id = $1", *o.UserID
	}

	return "c.anon_id = $1", *o.AnonID
}
