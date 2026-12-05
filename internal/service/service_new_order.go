package service

// Register a new order in the system
func (s GMService) NewOrder(userLogin string, id uint64) error {
	ok := verifyOrderId(id)
	if !ok {
		return ErrInvalidOrderId
	}

	login, ok := s.store.GetUserByOrder(id)

	if ok && login == userLogin {
		return ErrOrderReupload
	}

	if ok {
		return ErrOrderDuplication
	}

	s.store.NewOrder(id, userLogin)

	return nil
}

func verifyOrderId(id uint64) bool {
	var remainingNumber = id
	var sum uint64 = 0
	var flag = false

	for remainingNumber > 0 {
		digit := remainingNumber % 10
		if flag {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		remainingNumber /= 10
		flag = !flag
	}

	return sum%10 == 0
}
