package service

import "time"

// Register a new order in the system
func (s GMService) NewOrder(userLogin string, id string, timestamp time.Time) error {
	ok := verifyOrderId(id)
	if !ok {
		return ErrInvalidOrderId
	}

	login, ok, err := s.store.GetUserByOrder(id)

	if err != nil {
		return err
	}

	if ok && login == userLogin {
		return ErrOrderReupload
	}

	if ok {
		return ErrOrderDuplication
	}

	err = s.store.NewOrder(id, userLogin, timestamp)
	if err != nil {
		return err
	}

	return nil
}

func verifyOrderId(id string) bool {
	number := []rune(id)
	var index = len(number)
	var sum uint = 0
	var flag = false

	for index > 0 {
		digit := uint(number[index-1] - '0')
		if flag {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		index -= 1
		flag = !flag
	}

	return sum%10 == 0
}
