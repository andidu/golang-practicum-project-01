package datastorage

type MockStorage struct {
	userMap   map[string]string
	orderMap  map[uint64]string
	secretKey string
}

func NewMockDataStorage(secretKey string) MockStorage {
	return MockStorage{
		userMap:   map[string]string{},
		orderMap:  map[uint64]string{},
		secretKey: secretKey,
	}
}

func (s MockStorage) DoesUserExist(login string) (bool, error) {
	_, ok := s.userMap[login]
	return ok, nil
}

func (s MockStorage) VerifyPassword(login, pasword string) (bool, error) {
	if b, _ := s.DoesUserExist(login); !b {
		return false, nil
	}
	return s.userMap[login] == pasword, nil
}

func (s MockStorage) NewUser(login, password string) error {
	s.userMap[login] = password
	return nil
}

func (s MockStorage) GetUserByOrder(orderId uint64) (string, bool, error) {
	v, ok := s.orderMap[orderId]
	return v, ok, nil
}

func (s MockStorage) NewOrder(orderId uint64, login string) error {
	s.orderMap[orderId] = login
	return nil
}

func (s MockStorage) GetOrdersByUser(login string) ([]uint64, error) {
	orders := make([]uint64, 0)
	for order, user := range s.orderMap {
		if user == login {
			orders = append(orders, order)
		}
	}

	return orders, nil
}
