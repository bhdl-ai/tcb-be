package mapper

import (
	"tcb-be/pkg/dto"
	"tcb-be/pkg/model"
)

func MerchantToDTO(m *model.Merchant) *dto.Merchant {
	if m == nil {
		return nil
	}
	return &dto.Merchant{
		DTO:  BaseToDTO(m.Model),
		Code: m.Code,
	}
}
