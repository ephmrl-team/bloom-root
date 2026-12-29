package mappers

import (
	"time"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/protocol"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func MapTimeToProto(value time.Time) *timestamppb.Timestamp {
	if value.IsZero() {
		return nil
	}
	return timestamppb.New(value)
}

func MapTimePtrToProto(value *time.Time) *timestamppb.Timestamp {
	if value == nil {
		return nil
	}
	return MapTimeToProto(*value)
}

func mapProtoTime(value *timestamppb.Timestamp) time.Time {
	if value == nil {
		return time.Time{}
	}
	return value.AsTime()
}

func mapProtoTimePtr(value *timestamppb.Timestamp) *time.Time {
	if value == nil {
		return nil
	}
	mapped := value.AsTime()
	return &mapped
}

func mapStringPtrToProto(value *string) *string {
	if value == nil {
		return nil
	}
	mapped := *value
	return &mapped
}

func mapProtoStringPtr(value *string) *string {
	if value == nil {
		return nil
	}
	mapped := *value
	return &mapped
}

func MapUserToProto(user *domain.User) *protocol.User {
	if user == nil {
		return nil
	}
	return &protocol.User{
		Id:                user.ID,
		Username:          user.Username,
		DisplayName:       mapStringPtrToProto(user.DisplayName),
		Description:       mapStringPtrToProto(user.Description),
		Avatar:            mapStringPtrToProto(user.Avatar),
		AvatarThumbhash:   mapStringPtrToProto(user.AvatarThumbhash),
		MlKem768PublicKey: user.MlKemPublicKey,
		X448PublicKey:     user.EcdhPublicKey,
		Ed448PublicKey:    user.EdPublicKey,
		Date:              MapTimeToProto(user.Date),
		IsBlocked:         user.IsBlocked,
	}
}

func MapProtoToUser(user *protocol.User) *domain.User {
	if user == nil {
		return nil
	}
	return &domain.User{
		ID:              user.GetId(),
		Username:        user.GetUsername(),
		DisplayName:     mapProtoStringPtr(user.DisplayName),
		Description:     mapProtoStringPtr(user.Description),
		Avatar:          mapProtoStringPtr(user.Avatar),
		AvatarThumbhash: mapProtoStringPtr(user.AvatarThumbhash),
		MlKemPublicKey:  user.GetMlKem768PublicKey(),
		EcdhPublicKey:   user.GetX448PublicKey(),
		EdPublicKey:     user.GetEd448PublicKey(),
		Date:            mapProtoTime(user.GetDate()),
		IsBlocked:       user.GetIsBlocked(),
	}
}

func MapUserSliceToProto(users []domain.User) []*protocol.User {
	mapped := make([]*protocol.User, 0, len(users))
	for index := range users {
		mapped = append(mapped, MapUserToProto(&users[index]))
	}
	return mapped
}

func MapUserListToProto(users []domain.User) *protocol.UserList {
	return &protocol.UserList{Users: MapUserSliceToProto(users)}
}

func MapUserBlockStateToProto(state *domain.UserBlockState) *protocol.UserBlockState {
	if state == nil {
		return nil
	}
	return &protocol.UserBlockState{
		UserId:    state.UserID,
		IsBlocked: state.IsBlocked,
	}
}

func MapSuccessToProto(success bool) *protocol.SuccessResponse {
	return &protocol.SuccessResponse{Success: success}
}
