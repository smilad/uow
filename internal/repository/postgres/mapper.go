package postgres

import (
	"fmt"

	"github.com/miladsoleymani/uow/internal/domain/entity"
	"github.com/miladsoleymani/uow/internal/domain/valueobject"
	"github.com/miladsoleymani/uow/internal/model"
)

func userModelToEntity(m model.UserModel) (*entity.User, error) {
	email, err := valueobject.NewEmail(m.Email)
	if err != nil {
		return nil, fmt.Errorf("invalid email in db: %w", err)
	}
	return entity.ReconstituteUser(m.ID, m.Name, email, m.CreatedAt), nil
}

func userEntityToModel(u *entity.User) model.UserModel {
	return model.UserModel{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email.String(),
		CreatedAt: u.CreatedAt,
	}
}

func orderModelToEntity(o model.OrderModel, items []model.OrderItemModel) *entity.Order {
	domainItems := make([]entity.OrderItem, len(items))
	for i, it := range items {
		domainItems[i] = entity.OrderItem{
			ProductID: it.ProductID,
			Name:      it.Name,
			Quantity:  it.Quantity,
			Price:     valueobject.Money{Amount: it.Price, Currency: it.Currency},
		}
	}
	total := valueobject.Money{Amount: o.TotalAmount, Currency: o.Currency}
	return entity.ReconstituteOrder(o.ID, o.UserID, domainItems, total, entity.OrderStatus(o.Status), o.CreatedAt)
}

func orderEntityToModel(o *entity.Order) (model.OrderModel, []model.OrderItemModel) {
	om := model.OrderModel{
		ID:          o.ID,
		UserID:      o.UserID,
		TotalAmount: o.TotalAmount.Amount,
		Currency:    o.TotalAmount.Currency,
		Status:      string(o.Status),
		CreatedAt:   o.CreatedAt,
	}
	items := make([]model.OrderItemModel, len(o.Items))
	for i, it := range o.Items {
		items[i] = model.OrderItemModel{
			ID:        fmt.Sprintf("%s-%d", o.ID, i),
			OrderID:   o.ID,
			ProductID: it.ProductID,
			Name:      it.Name,
			Quantity:  it.Quantity,
			Price:     it.Price.Amount,
			Currency:  it.Price.Currency,
		}
	}
	return om, items
}
