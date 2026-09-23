package mapper

import (
	"time"

	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/errs"
	"github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/model"
	pb "github.com/DenisVinokurov12/go-order-processing-system/order-service/internal/pb/order"
)

var domainToProtoStatuses = map[model.OrderStatus]pb.OrderStatus{
	model.ORDER_STATUS_UNSPECIFIED: pb.OrderStatus_ORDER_STATUS_UNSPECIFIED,
	model.ORDER_STATUS_NEW:         pb.OrderStatus_ORDER_STATUS_NEW,
	model.ORDER_STATUS_PAID:        pb.OrderStatus_ORDER_STATUS_PAID,
	model.ORDER_STATUS_DONE:        pb.OrderStatus_ORDER_STATUS_DONE,
	model.ORDER_STATUS_CANCELLED:   pb.OrderStatus_ORDER_STATUS_CANCELLED,
}

var protoToDomainStatuses = map[pb.OrderStatus]model.OrderStatus{
	pb.OrderStatus_ORDER_STATUS_UNSPECIFIED: model.ORDER_STATUS_UNSPECIFIED,
	pb.OrderStatus_ORDER_STATUS_NEW:         model.ORDER_STATUS_NEW,
	pb.OrderStatus_ORDER_STATUS_PAID:        model.ORDER_STATUS_PAID,
	pb.OrderStatus_ORDER_STATUS_DONE:        model.ORDER_STATUS_DONE,
	pb.OrderStatus_ORDER_STATUS_CANCELLED:   model.ORDER_STATUS_CANCELLED,
}

func ToProtoOrder(order *model.Order) *pb.Order {
	return &pb.Order{
		Id:        order.ID,
		UserId:    order.UserID,
		Amount:    order.Amount,
		Status:    DomainToProtoOrderStatus(order.Status),
		CreatedAt: order.CreatedAt.Format(time.RFC3339),
	}
}

func ToProtoOrders(orders []*model.Order) []*pb.Order {
	var result []*pb.Order

	for _, order := range orders {
		result = append(result, ToProtoOrder(order))
	}

	return result
}

func ProtoToDomainOrderStatus(status pb.OrderStatus) (model.OrderStatus, error) {
	if domainStatus, ok := protoToDomainStatuses[status]; ok {
		return domainStatus, nil
	}

	return 0, errs.ErrInvalidStatusCode
}

func DomainToProtoOrderStatus(status model.OrderStatus) pb.OrderStatus {
	return domainToProtoStatuses[status]
}
